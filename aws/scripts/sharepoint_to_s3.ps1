###############################################################################
# SharePoint to S3 Quick Sync Script
# Downloads documents from SharePoint and uploads to AWS S3
###############################################################################

param(
    [Parameter(Mandatory=$true, HelpMessage="SharePoint site URL")]
    [string]$SharePointSiteUrl,
    
    [Parameter(Mandatory=$true, HelpMessage="Document library name")]
    [string]$DocumentLibrary = "Documents",
    
    [Parameter(Mandatory=$true, HelpMessage="S3 bucket name")]
    [string]$S3BucketName,
    
    [string]$S3Prefix = "documents/",
    [string]$FileFilter = "*.*",
    [switch]$DryRun,
    [switch]$Help
)

function Show-Help {
    Write-Host @"

SharePoint to S3 Quick Sync Script
===================================

Syncs documents from SharePoint Online to AWS S3 bucket

Prerequisites:
  1. Install-Module -Name PnP.PowerShell
  2. Install-Module -Name AWS.Tools.S3
  3. Configure AWS credentials (aws configure)

Usage:
  .\SharePoint-to-S3-Quick.ps1 `
    -SharePointSiteUrl "https://tenant.sharepoint.com/sites/Site" `
    -DocumentLibrary "Documents" `
    -S3BucketName "your-bucket-name"

Parameters:
  -SharePointSiteUrl    Full URL to your SharePoint site
  -DocumentLibrary      Name of document library (default: Documents)
  -S3BucketName         Name of your S3 bucket
  -S3Prefix             S3 folder prefix (default: documents/)
  -FileFilter           Filter files (e.g., *.pdf) (default: *.*)
  -DryRun               Show what would be synced without uploading
  -Help                 Show this help message

Examples:
  # Basic sync
  .\SharePoint-to-S3-Quick.ps1 `
    -SharePointSiteUrl "https://contoso.sharepoint.com/sites/Docs" `
    -DocumentLibrary "Shared Documents" `
    -S3BucketName "my-bucket"

  # Sync only PDFs
  .\SharePoint-to-S3-Quick.ps1 `
    -SharePointSiteUrl "https://contoso.sharepoint.com/sites/Docs" `
    -DocumentLibrary "Documents" `
    -S3BucketName "my-bucket" `
    -FileFilter "*.pdf"

  # Dry run (preview only)
  .\SharePoint-to-S3-Quick.ps1 `
    -SharePointSiteUrl "https://contoso.sharepoint.com/sites/Docs" `
    -DocumentLibrary "Documents" `
    -S3BucketName "my-bucket" `
    -DryRun

"@
}

if ($Help) {
    Show-Help
    exit 0
}

# Check prerequisites
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "SharePoint to S3 Document Sync" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "Checking prerequisites..." -ForegroundColor Yellow

# Check PnP.PowerShell
if (-not (Get-Module -ListAvailable -Name PnP.PowerShell)) {
    Write-Host "ERROR: PnP.PowerShell module not found!" -ForegroundColor Red
    Write-Host "Install with: Install-Module -Name PnP.PowerShell -Force" -ForegroundColor Yellow
    exit 1
}

# Check AWS.Tools.S3
if (-not (Get-Module -ListAvailable -Name AWS.Tools.S3)) {
    Write-Host "ERROR: AWS.Tools.S3 module not found!" -ForegroundColor Red
    Write-Host "Install with: Install-Module -Name AWS.Tools.S3 -Force" -ForegroundColor Yellow
    exit 1
}

Write-Host "✓ Prerequisites OK" -ForegroundColor Green
Write-Host ""

# Import modules
Import-Module PnP.PowerShell -WarningAction SilentlyContinue
Import-Module AWS.Tools.S3 -WarningAction SilentlyContinue

# Create temp directory
$tempDir = Join-Path $env:TEMP "SharePointSync_$(Get-Date -Format 'yyyyMMddHHmmss')"
New-Item -ItemType Directory -Path $tempDir -Force | Out-Null

# Stats
$stats = @{
    Found = 0
    Filtered = 0
    Uploaded = 0
    Errors = 0
}

try {
    # Connect to SharePoint
    Write-Host "Connecting to SharePoint..." -ForegroundColor Yellow
    Write-Host "  Site: $SharePointSiteUrl" -ForegroundColor Gray
    Write-Host "  Library: $DocumentLibrary" -ForegroundColor Gray
    Write-Host ""
    
    Connect-PnPOnline -Url $SharePointSiteUrl -Interactive
    Write-Host "✓ Connected to SharePoint" -ForegroundColor Green
    Write-Host ""
    
    # Verify S3 bucket exists
    Write-Host "Verifying S3 bucket..." -ForegroundColor Yellow
    try {
        Get-S3Bucket -BucketName $S3BucketName | Out-Null
        Write-Host "✓ S3 bucket '$S3BucketName' found" -ForegroundColor Green
    }
    catch {
        Write-Host "ERROR: Cannot access S3 bucket '$S3BucketName'" -ForegroundColor Red
        Write-Host "Make sure the bucket exists and you have permissions" -ForegroundColor Yellow
        exit 1
    }
    Write-Host ""
    
    # Get files from SharePoint
    Write-Host "Fetching files from SharePoint..." -ForegroundColor Yellow
    $items = Get-PnPListItem -List $DocumentLibrary -PageSize 500
    
    Write-Host "Found $($items.Count) items in library" -ForegroundColor White
    Write-Host ""
    
    if ($DryRun) {
        Write-Host "DRY RUN MODE - No files will be uploaded" -ForegroundColor Magenta
        Write-Host ""
    }
    
    # Process each item
    foreach ($item in $items) {
        # Skip folders
        if ($item.FileSystemObjectType -eq "Folder") {
            continue
        }
        
        $stats.Found++
        
        $fileName = $item.FieldValues.FileLeafRef
        $fileRef = $item.FieldValues.FileRef
        $fileSize = $item.FieldValues.File_x0020_Size
        
        # Apply filter
        if ($fileName -notlike $FileFilter) {
            $stats.Filtered++
            continue
        }
        
        Write-Host "[$($stats.Found)/$($items.Count)] $fileName" -ForegroundColor White
        Write-Host "  Size: $([math]::Round($fileSize/1KB, 2)) KB" -ForegroundColor Gray
        
        if ($DryRun) {
            Write-Host "  Would upload to: s3://$S3BucketName/$S3Prefix$fileName" -ForegroundColor Cyan
            $stats.Uploaded++
            Write-Host ""
            continue
        }
        
        try {
            # Download from SharePoint
            $localPath = Join-Path $tempDir $fileName
            Write-Host "  Downloading from SharePoint..." -ForegroundColor Gray
            Get-PnPFile -Url $fileRef -Path $tempDir -FileName $fileName -AsFile -Force | Out-Null
            
            # Upload to S3
            $s3Key = "$S3Prefix$fileName"
            Write-Host "  Uploading to S3..." -ForegroundColor Gray
            
            Write-S3Object `
                -BucketName $S3BucketName `
                -File $localPath `
                -Key $s3Key `
                -CannedACLName private
            
            # Clean up local file
            Remove-Item $localPath -Force -ErrorAction SilentlyContinue
            
            $stats.Uploaded++
            Write-Host "  ✓ Uploaded to s3://$S3BucketName/$s3Key" -ForegroundColor Green
        }
        catch {
            $stats.Errors++
            Write-Host "  ✗ Error: $_" -ForegroundColor Red
        }
        
        Write-Host ""
    }
    
    # Summary
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Cyan
    if ($DryRun) {
        Write-Host "Dry Run Complete!" -ForegroundColor Magenta
    } else {
        Write-Host "Sync Complete!" -ForegroundColor Green
    }
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Total items found:      $($stats.Found)" -ForegroundColor White
    Write-Host "Filtered out:           $($stats.Filtered)" -ForegroundColor Gray
    
    if ($DryRun) {
        Write-Host "Would upload:           $($stats.Uploaded)" -ForegroundColor Cyan
    } else {
        Write-Host "Successfully uploaded:  $($stats.Uploaded)" -ForegroundColor Green
        Write-Host "Errors:                 $($stats.Errors)" -ForegroundColor $(if ($stats.Errors -gt 0) { "Red" } else { "White" })
    }
    Write-Host ""
    
    if (-not $DryRun -and $stats.Uploaded -gt 0) {
        Write-Host "Files uploaded to: s3://$S3BucketName/$S3Prefix" -ForegroundColor Green
        Write-Host ""
        Write-Host "Next steps:" -ForegroundColor Yellow
        Write-Host "  1. Verify files in S3:" -ForegroundColor Gray
        Write-Host "     aws s3 ls s3://$S3BucketName/$S3Prefix" -ForegroundColor Gray
        Write-Host ""
        Write-Host "  2. Process with your RAG application" -ForegroundColor Gray
        Write-Host ""
    }
}
catch {
    Write-Host ""
    Write-Host "ERROR: $_" -ForegroundColor Red
    Write-Host ""
    Write-Host "Troubleshooting:" -ForegroundColor Yellow
    Write-Host "  - Verify SharePoint URL is correct" -ForegroundColor Gray
    Write-Host "  - Check you have permissions to the document library" -ForegroundColor Gray
    Write-Host "  - Ensure AWS credentials are configured (aws configure)" -ForegroundColor Gray
    Write-Host "  - Verify S3 bucket name is correct" -ForegroundColor Gray
    Write-Host ""
    exit 1
}
finally {
    # Disconnect from SharePoint
    try {
        Disconnect-PnPOnline -ErrorAction SilentlyContinue
    } catch {}
    
    # Clean up temp directory
    if (Test-Path $tempDir) {
        Remove-Item $tempDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}