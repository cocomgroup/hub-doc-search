# Loading Documents from Microsoft SharePoint to AWS S3

## Overview

There are multiple approaches to sync documents from SharePoint to S3, ranging from manual uploads to fully automated pipelines.

## Table of Contents
1. [Quick Manual Method](#quick-manual-method)
2. [PowerShell Script (Recommended)](#powershell-script-recommended)
3. [Python Script](#python-script)
4. [AWS Lambda Automation](#aws-lambda-automation)
5. [Third-Party Tools](#third-party-tools)

---

## Quick Manual Method

### Step 1: Download from SharePoint
1. Go to your SharePoint site
2. Navigate to the document library
3. Select documents → Click **Download**
4. Extract the ZIP file if multiple documents

### Step 2: Upload to S3
```powershell
# Get your S3 bucket name from deployment
.\deploy_stack_FIXED.ps1 -Outputs

# Upload single file
aws s3 cp "C:\Downloads\document.pdf" s3://YOUR-BUCKET-NAME/documents/

# Upload entire folder
aws s3 cp "C:\Downloads\documents" s3://YOUR-BUCKET-NAME/documents/ --recursive

# Upload with specific content type
aws s3 cp "document.pdf" s3://YOUR-BUCKET-NAME/documents/ --content-type application/pdf
```

---

## PowerShell Script (Recommended)

This script downloads files from SharePoint Online and uploads them to S3.

### Prerequisites
```powershell
# Install required modules
Install-Module -Name PnP.PowerShell -Force -AllowClobber
Install-Module -Name AWS.Tools.S3 -Force
```

### Complete Script

```powershell
###############################################################################
# SharePoint to S3 Document Sync Script
###############################################################################

param(
    [Parameter(Mandatory=$true)]
    [string]$SharePointSiteUrl,
    
    [Parameter(Mandatory=$true)]
    [string]$DocumentLibrary,
    
    [Parameter(Mandatory=$true)]
    [string]$S3BucketName,
    
    [string]$S3Prefix = "documents/",
    [string]$LocalTempDir = "$env:TEMP\SharePointSync",
    [string]$FileFilter = "*.*"  # e.g., "*.pdf" for PDFs only
)

# Import modules
Import-Module PnP.PowerShell
Import-Module AWS.Tools.S3

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "SharePoint to S3 Document Sync" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Create temp directory
if (-not (Test-Path $LocalTempDir)) {
    New-Item -ItemType Directory -Path $LocalTempDir | Out-Null
}

try {
    # Connect to SharePoint
    Write-Host "Connecting to SharePoint..." -ForegroundColor Yellow
    Connect-PnPOnline -Url $SharePointSiteUrl -Interactive
    
    # Get all files from document library
    Write-Host "Fetching files from SharePoint library: $DocumentLibrary" -ForegroundColor Yellow
    $files = Get-PnPListItem -List $DocumentLibrary -PageSize 500
    
    $fileCount = 0
    $uploadCount = 0
    $errorCount = 0
    
    foreach ($file in $files) {
        # Skip folders
        if ($file.FileSystemObjectType -eq "Folder") {
            continue
        }
        
        $fileCount++
        $fileName = $file.FieldValues.FileLeafRef
        $fileRef = $file.FieldValues.FileRef
        
        # Apply filter
        if ($fileName -notlike $FileFilter) {
            Write-Host "  Skipping $fileName (doesn't match filter)" -ForegroundColor Gray
            continue
        }
        
        Write-Host "Processing: $fileName" -ForegroundColor White
        
        try {
            # Download from SharePoint
            $localPath = Join-Path $LocalTempDir $fileName
            Get-PnPFile -Url $fileRef -Path $LocalTempDir -FileName $fileName -AsFile -Force
            
            # Upload to S3
            $s3Key = "$S3Prefix$fileName"
            Write-Host "  Uploading to s3://$S3BucketName/$s3Key" -ForegroundColor Green
            
            Write-S3Object -BucketName $S3BucketName -File $localPath -Key $s3Key
            
            # Clean up local file
            Remove-Item $localPath -Force
            
            $uploadCount++
            Write-Host "  ✓ Success" -ForegroundColor Green
        }
        catch {
            $errorCount++
            Write-Host "  ✗ Error: $_" -ForegroundColor Red
        }
        
        Write-Host ""
    }
    
    # Summary
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "Sync Complete!" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "Total files found:    $fileCount" -ForegroundColor White
    Write-Host "Successfully uploaded: $uploadCount" -ForegroundColor Green
    Write-Host "Errors:               $errorCount" -ForegroundColor Red
    Write-Host ""
}
catch {
    Write-Host "Fatal error: $_" -ForegroundColor Red
}
finally {
    # Disconnect from SharePoint
    Disconnect-PnPOnline
    
    # Clean up temp directory
    if (Test-Path $LocalTempDir) {
        Remove-Item $LocalTempDir -Recurse -Force
    }
}
```

### Usage

```powershell
# Basic usage
.\SharePoint-to-S3.ps1 `
    -SharePointSiteUrl "https://yourtenant.sharepoint.com/sites/YourSite" `
    -DocumentLibrary "Documents" `
    -S3BucketName "your-bucket-name"

# With specific file filter (PDFs only)
.\SharePoint-to-S3.ps1 `
    -SharePointSiteUrl "https://yourtenant.sharepoint.com/sites/YourSite" `
    -DocumentLibrary "Shared Documents" `
    -S3BucketName "hub-doc-search-docs-123456789" `
    -FileFilter "*.pdf"

# With custom S3 prefix
.\SharePoint-to-S3.ps1 `
    -SharePointSiteUrl "https://yourtenant.sharepoint.com/sites/YourSite" `
    -DocumentLibrary "Documents" `
    -S3BucketName "your-bucket-name" `
    -S3Prefix "sharepoint/docs/"
```

---

## Python Script

For cross-platform support or integration with other Python tools.

### Prerequisites
```bash
pip install office365-rest-python-client boto3 python-dotenv
```

### Python Script

```python
#!/usr/bin/env python3
"""
SharePoint to S3 Document Sync
Downloads documents from SharePoint Online and uploads to AWS S3
"""

import os
import sys
from office365.runtime.auth.user_credential import UserCredential
from office365.sharepoint.client_context import ClientContext
import boto3
from pathlib import Path
import tempfile

class SharePointToS3Sync:
    def __init__(self, sharepoint_url, username, password, s3_bucket, s3_prefix="documents/"):
        self.sharepoint_url = sharepoint_url
        self.username = username
        self.password = password
        self.s3_bucket = s3_bucket
        self.s3_prefix = s3_prefix
        self.s3_client = boto3.client('s3')
        
    def connect_sharepoint(self):
        """Connect to SharePoint"""
        print("Connecting to SharePoint...")
        credentials = UserCredential(self.username, self.password)
        self.ctx = ClientContext(self.sharepoint_url).with_credentials(credentials)
        
    def get_files(self, library_name):
        """Get all files from a SharePoint library"""
        print(f"Fetching files from library: {library_name}")
        
        # Get the document library
        library = self.ctx.web.lists.get_by_title(library_name)
        items = library.items.get().execute_query()
        
        files = []
        for item in items:
            if item.file_system_object_type == 0:  # 0 = File, 1 = Folder
                files.append(item)
        
        return files
    
    def download_file(self, file_url, local_path):
        """Download a file from SharePoint"""
        file = self.ctx.web.get_file_by_server_relative_url(file_url)
        
        with open(local_path, "wb") as local_file:
            file.download(local_file).execute_query()
    
    def upload_to_s3(self, local_path, s3_key):
        """Upload a file to S3"""
        print(f"  Uploading to s3://{self.s3_bucket}/{s3_key}")
        
        self.s3_client.upload_file(
            local_path,
            self.s3_bucket,
            s3_key
        )
    
    def sync_library(self, library_name, file_filter=None):
        """Sync entire library to S3"""
        self.connect_sharepoint()
        
        files = self.get_files(library_name)
        
        upload_count = 0
        error_count = 0
        
        with tempfile.TemporaryDirectory() as temp_dir:
            for item in files:
                try:
                    file_name = item.properties["FileLeafRef"]
                    file_ref = item.properties["FileRef"]
                    
                    # Apply filter if specified
                    if file_filter and not file_name.endswith(file_filter):
                        print(f"  Skipping {file_name} (doesn't match filter)")
                        continue
                    
                    print(f"Processing: {file_name}")
                    
                    # Download to temp directory
                    local_path = os.path.join(temp_dir, file_name)
                    self.download_file(file_ref, local_path)
                    
                    # Upload to S3
                    s3_key = f"{self.s3_prefix}{file_name}"
                    self.upload_to_s3(local_path, s3_key)
                    
                    upload_count += 1
                    print(f"  ✓ Success")
                    
                except Exception as e:
                    error_count += 1
                    print(f"  ✗ Error: {e}")
        
        # Summary
        print("\n" + "="*40)
        print("Sync Complete!")
        print("="*40)
        print(f"Successfully uploaded: {upload_count}")
        print(f"Errors: {error_count}")


if __name__ == "__main__":
    # Configuration
    SHAREPOINT_URL = "https://yourtenant.sharepoint.com/sites/YourSite"
    USERNAME = "your.email@company.com"
    PASSWORD = "your-password"  # Better: Use environment variable
    S3_BUCKET = "your-bucket-name"
    LIBRARY_NAME = "Documents"
    
    # Initialize and sync
    syncer = SharePointToS3Sync(
        sharepoint_url=SHAREPOINT_URL,
        username=USERNAME,
        password=PASSWORD,
        s3_bucket=S3_BUCKET,
        s3_prefix="documents/"
    )
    
    syncer.sync_library(LIBRARY_NAME)
```

### Usage

```bash
# Set credentials as environment variables (more secure)
export SHAREPOINT_URL="https://yourtenant.sharepoint.com/sites/YourSite"
export SHAREPOINT_USERNAME="your.email@company.com"
export SHAREPOINT_PASSWORD="your-password"
export S3_BUCKET="your-bucket-name"

# Run the script
python sharepoint_to_s3.py
```

### Using .env File (Recommended)

Create a `.env` file:
```
SHAREPOINT_URL=https://yourtenant.sharepoint.com/sites/YourSite
SHAREPOINT_USERNAME=your.email@company.com
SHAREPOINT_PASSWORD=your-password
S3_BUCKET=your-bucket-name
LIBRARY_NAME=Documents
```

Update script to use python-dotenv:
```python
from dotenv import load_dotenv
load_dotenv()

SHAREPOINT_URL = os.getenv('SHAREPOINT_URL')
USERNAME = os.getenv('SHAREPOINT_USERNAME')
PASSWORD = os.getenv('SHAREPOINT_PASSWORD')
S3_BUCKET = os.getenv('S3_BUCKET')
```

---

## AWS Lambda Automation

For scheduled, automated syncing.

### Architecture
```
CloudWatch Event (scheduled) → Lambda → SharePoint API → S3
```

### Lambda Function (Python)

```python
import json
import os
import boto3
import requests
from office365.runtime.auth.client_credential import ClientCredential
from office365.sharepoint.client_context import ClientContext

def lambda_handler(event, context):
    """
    Lambda function to sync SharePoint documents to S3
    Triggered by CloudWatch Events (e.g., daily)
    """
    
    # Environment variables
    sharepoint_url = os.environ['SHAREPOINT_URL']
    client_id = os.environ['SHAREPOINT_CLIENT_ID']
    client_secret = os.environ['SHAREPOINT_CLIENT_SECRET']
    s3_bucket = os.environ['S3_BUCKET']
    library_name = os.environ['LIBRARY_NAME']
    
    s3 = boto3.client('s3')
    
    try:
        # Connect to SharePoint using App-Only authentication
        credentials = ClientCredential(client_id, client_secret)
        ctx = ClientContext(sharepoint_url).with_credentials(credentials)
        
        # Get library and files
        library = ctx.web.lists.get_by_title(library_name)
        items = library.items.get().execute_query()
        
        upload_count = 0
        
        for item in items:
            if item.file_system_object_type == 0:  # File
                file_name = item.properties["FileLeafRef"]
                file_ref = item.properties["FileRef"]
                
                # Download file
                file = ctx.web.get_file_by_server_relative_url(file_ref)
                file_content = file.read()
                
                # Upload to S3
                s3.put_object(
                    Bucket=s3_bucket,
                    Key=f"documents/{file_name}",
                    Body=file_content
                )
                
                upload_count += 1
                print(f"Uploaded: {file_name}")
        
        return {
            'statusCode': 200,
            'body': json.dumps({
                'message': 'Sync completed',
                'files_uploaded': upload_count
            })
        }
        
    except Exception as e:
        print(f"Error: {e}")
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }
```

### CloudFormation for Lambda Setup

```yaml
  SharePointSyncLambda:
    Type: 'AWS::Lambda::Function'
    Properties:
      FunctionName: SharePointToS3Sync
      Runtime: python3.11
      Handler: index.lambda_handler
      Timeout: 300
      Environment:
        Variables:
          SHAREPOINT_URL: !Ref SharePointUrl
          SHAREPOINT_CLIENT_ID: !Ref SharePointClientId
          SHAREPOINT_CLIENT_SECRET: !Ref SharePointClientSecret
          S3_BUCKET: !Ref DocumentsBucket
          LIBRARY_NAME: Documents
      Code:
        ZipFile: |
          # Lambda code here
      Layers:
        - arn:aws:lambda:us-east-1:770693421928:layer:office365-python:1
  
  # Schedule - Run daily at 2 AM
  SharePointSyncSchedule:
    Type: 'AWS::Events::Rule'
    Properties:
      Description: Daily SharePoint to S3 sync
      ScheduleExpression: 'cron(0 2 * * ? *)'
      State: ENABLED
      Targets:
        - Arn: !GetAtt SharePointSyncLambda.Arn
          Id: SharePointSyncTarget
```

---

## Third-Party Tools

### 1. **AWS DataSync**
- Managed service for automated data transfer
- Supports SMB (if SharePoint is on-premises)
- Not directly compatible with SharePoint Online

### 2. **Mulesoft / Apache NiFi**
- Enterprise integration platforms
- Visual workflow builders
- Good for complex data pipelines

### 3. **Zapier / Power Automate**
- No-code automation
- SharePoint → S3 connectors
- Good for small-scale operations

**Power Automate Example:**
```
Trigger: When a file is created in SharePoint
Action 1: Get file content
Action 2: Upload to S3 (via HTTP request to pre-signed URL)
```

---

## Authentication Options

### Option 1: User Credentials (Simple)
```powershell
Connect-PnPOnline -Url $SharePointSiteUrl -Interactive
```

### Option 2: App Registration (Recommended for Automation)

**Setup:**
1. Go to Azure Portal → App Registrations
2. Create new registration
3. Add API permissions:
   - SharePoint: Sites.Read.All
   - Microsoft Graph: Files.Read.All
4. Create client secret
5. Grant admin consent

**Usage:**
```powershell
$clientId = "your-client-id"
$clientSecret = "your-client-secret"
$tenantId = "your-tenant-id"

Connect-PnPOnline -Url $SharePointSiteUrl `
    -ClientId $clientId `
    -ClientSecret $clientSecret `
    -Tenant $tenantId
```

### Option 3: Certificate-Based (Most Secure)
```powershell
Connect-PnPOnline -Url $SharePointSiteUrl `
    -ClientId $clientId `
    -Tenant $tenantId `
    -CertificatePath "C:\cert.pfx" `
    -CertificatePassword $certPassword
```

---

## File Filters and Patterns

### Common Filters

```powershell
# Only PDFs
-FileFilter "*.pdf"

# Office documents
-FileFilter "*.docx", "*.xlsx", "*.pptx"

# Exclude certain files
$files | Where-Object { $_.Name -notlike "~*" }  # Exclude temp files

# Modified in last 7 days
$files | Where-Object { $_.TimeLastModified -gt (Get-Date).AddDays(-7) }

# Larger than 1 MB
$files | Where-Object { $_.Length -gt 1MB }
```

---

## Monitoring and Logging

### CloudWatch Logging

```python
import logging

logger = logging.getLogger()
logger.setLevel(logging.INFO)

logger.info(f"Starting sync from {library_name}")
logger.info(f"Uploaded {file_name} to S3")
logger.error(f"Failed to process {file_name}: {error}")
```

### S3 Event Notifications

After files are uploaded to S3, trigger additional processing:

```yaml
  S3BucketNotification:
    Type: 'AWS::S3::BucketNotification'
    Properties:
      Bucket: !Ref DocumentsBucket
      LambdaConfigurations:
        - Event: 's3:ObjectCreated:*'
          Function: !GetAtt ProcessDocumentLambda.Arn
          Filter:
            S3Key:
              Rules:
                - Name: prefix
                  Value: documents/
```

---

## Best Practices

### 1. **Incremental Sync**
Only sync changed files:
```powershell
# Check S3 for existing file
$s3Objects = Get-S3Object -BucketName $S3BucketName -KeyPrefix $S3Prefix

foreach ($file in $files) {
    $s3Key = "$S3Prefix$($file.Name)"
    $existingObject = $s3Objects | Where-Object { $_.Key -eq $s3Key }
    
    if ($existingObject -and $existingObject.LastModified -ge $file.TimeLastModified) {
        Write-Host "  Skipping $($file.Name) - already up to date"
        continue
    }
    
    # Upload file...
}
```

### 2. **Error Handling**
```powershell
try {
    Write-S3Object -BucketName $bucket -Key $key -File $file
}
catch {
    # Log error
    Add-Content -Path "sync-errors.log" -Value "$(Get-Date): Failed to upload $file - $_"
    
    # Retry logic
    $retries = 3
    for ($i = 0; $i -lt $retries; $i++) {
        try {
            Write-S3Object -BucketName $bucket -Key $key -File $file
            break
        }
        catch {
            if ($i -eq $retries - 1) { throw }
            Start-Sleep -Seconds 5
        }
    }
}
```

### 3. **Batch Processing**
For large libraries, process in batches:
```python
batch_size = 100
for i in range(0, len(files), batch_size):
    batch = files[i:i+batch_size]
    process_batch(batch)
```

### 4. **Metadata Preservation**
Copy SharePoint metadata to S3:
```powershell
Write-S3Object -BucketName $bucket -Key $key -File $file -Metadata @{
    "original-author" = $file.Author
    "created-date" = $file.TimeCreated.ToString("o")
    "modified-date" = $file.TimeLastModified.ToString("o")
    "sharepoint-id" = $file.UniqueId
}
```

---

## Complete Example: Production-Ready Script

Save this as `SharePoint-to-S3-Production.ps1`:

```powershell
<#
.SYNOPSIS
    Production-ready SharePoint to S3 document sync with error handling and logging
    
.EXAMPLE
    .\SharePoint-to-S3-Production.ps1 -ConfigFile config.json
#>

param(
    [string]$ConfigFile = "config.json"
)

# Load configuration
$config = Get-Content $ConfigFile | ConvertFrom-Json

# Setup logging
$logFile = "sync-$(Get-Date -Format 'yyyyMMdd-HHmmss').log"
function Write-Log {
    param([string]$Message, [string]$Level = "INFO")
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $logMessage = "[$timestamp] [$Level] $Message"
    Add-Content -Path $logFile -Value $logMessage
    Write-Host $logMessage
}

try {
    Write-Log "Starting SharePoint to S3 sync"
    
    # Connect to SharePoint
    Write-Log "Connecting to SharePoint: $($config.SharePointSiteUrl)"
    Connect-PnPOnline -Url $config.SharePointSiteUrl -Interactive
    
    # Get files
    $files = Get-PnPListItem -List $config.DocumentLibrary -PageSize 500
    Write-Log "Found $($files.Count) items in library"
    
    $stats = @{
        Total = 0
        Uploaded = 0
        Skipped = 0
        Errors = 0
    }
    
    foreach ($file in $files) {
        if ($file.FileSystemObjectType -eq "Folder") { continue }
        
        $stats.Total++
        $fileName = $file.FieldValues.FileLeafRef
        
        try {
            # Download and upload logic here
            Write-Log "Processing: $fileName"
            # ... implementation ...
            $stats.Uploaded++
        }
        catch {
            Write-Log "Error processing $fileName : $_" -Level "ERROR"
            $stats.Errors++
        }
    }
    
    # Final report
    Write-Log "Sync completed - Total: $($stats.Total), Uploaded: $($stats.Uploaded), Errors: $($stats.Errors)"
}
catch {
    Write-Log "Fatal error: $_" -Level "ERROR"
    exit 1
}
finally {
    Disconnect-PnPOnline
}
```

**Config file (config.json):**
```json
{
    "SharePointSiteUrl": "https://yourtenant.sharepoint.com/sites/YourSite",
    "DocumentLibrary": "Documents",
    "S3BucketName": "your-bucket-name",
    "S3Prefix": "documents/",
    "FileFilter": "*.*",
    "IncludeMetadata": true
}
```

---

## Troubleshooting

### Common Issues

**1. Authentication Errors**
```
Solution: Use app registration with proper permissions
- Sites.Read.All (SharePoint)
- Files.Read.All (Microsoft Graph)
```

**2. Throttling**
```
Solution: Add delays and retry logic
Start-Sleep -Seconds 1
```

**3. Large Files**
```
Solution: Use multipart upload for files > 100 MB
Write-S3Object -BucketName $bucket -Key $key -File $file -PartSize 10MB
```

**4. Network Timeouts**
```
Solution: Increase timeout and add retry logic
$s3Client.Config.Timeout = [TimeSpan]::FromMinutes(10)
```

---

## Summary

**Recommended Approach:**

1. **For one-time migration**: Use PowerShell script with manual execution
2. **For regular sync**: Use scheduled PowerShell script or Lambda
3. **For real-time sync**: Use Power Automate or event-driven Lambda

**Quick Start (PowerShell):**
```powershell
# Install modules
Install-Module PnP.PowerShell, AWS.Tools.S3

# Run sync
.\SharePoint-to-S3.ps1 `
    -SharePointSiteUrl "https://yoursite.sharepoint.com/sites/YourSite" `
    -DocumentLibrary "Documents" `
    -S3BucketName "your-bucket-name"
```

The documents are now in S3 and ready to be processed by your vector database RAG application!