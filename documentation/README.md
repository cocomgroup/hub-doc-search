# AWS Bedrock Knowledge Base - CloudFormation Template

## Overview

This CloudFormation template creates a complete AWS Bedrock Knowledge Base infrastructure with:

- **Bedrock Knowledge Base**: Vector-based knowledge base for RAG applications
- **OpenSearch Serverless**: Vector database for storing embeddings
- **S3 Bucket**: Storage for source documents
- **IAM Roles**: Proper permissions for Bedrock to access resources
- **Data Source**: Configured S3 data source with chunking strategy

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                                                               │
│  Documents (S3 Bucket)                                        │
│    └── documents/                                             │
│         ├── doc1.pdf                                          │
│         ├── doc2.txt                                          │
│         └── doc3.docx                                         │
│                                                               │
└───────────────┬─────────────────────────────────────────────┘
                │
                │ Data Source sync
                ▼
┌─────────────────────────────────────────────────────────────┐
│                                                               │
│  Bedrock Knowledge Base                                       │
│    - Embedding Model: Titan Text v1/v2                        │
│    - Chunking: Fixed size (300 tokens, 20% overlap)          │
│                                                               │
└───────────────┬─────────────────────────────────────────────┘
                │
                │ Vector embeddings
                ▼
┌─────────────────────────────────────────────────────────────┐
│                                                               │
│  OpenSearch Serverless Collection                             │
│    - Type: VECTORSEARCH                                       │
│    - Index: bedrock-knowledge-base-index                      │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

## Prerequisites

- AWS Account with appropriate permissions
- AWS CLI configured
- Bedrock model access enabled in your region
  - Navigate to AWS Bedrock console
  - Request access to foundation models (especially Titan Embed models)

## Deployment

### Using AWS CLI

```bash
aws cloudformation create-stack \
  --stack-name my-bedrock-kb \
  --template-body file://bedrock-knowledge-base.yaml \
  --parameters \
    ParameterKey=KnowledgeBaseName,ParameterValue=MyKnowledgeBase \
    ParameterKey=EmbeddingModelId,ParameterValue=amazon.titan-embed-text-v2:0 \
  --capabilities CAPABILITY_NAMED_IAM \
  --region us-east-1
```

### Using AWS Console

1. Navigate to CloudFormation in AWS Console
2. Click "Create stack" → "With new resources"
3. Upload the `bedrock-knowledge-base.yaml` template
4. Fill in parameters:
   - **KnowledgeBaseName**: Name for your knowledge base
   - **EmbeddingModelId**: Choose embedding model (default: titan-embed-text-v1)
   - **VectorIndexName**: OpenSearch index name
   - **VectorFieldName**: Vector field name
5. Acknowledge IAM resource creation
6. Click "Create stack"

### Monitor Deployment

```bash
aws cloudformation describe-stacks \
  --stack-name my-bedrock-kb \
  --query 'Stacks[0].StackStatus'
```

## Parameters

| Parameter | Description | Default | Options |
|-----------|-------------|---------|---------|
| KnowledgeBaseName | Name for the Knowledge Base | MyKnowledgeBase | Any string |
| EmbeddingModelId | Embedding model to use | amazon.titan-embed-text-v1 | titan-embed-text-v1, titan-embed-text-v2:0, cohere variants |
| VectorIndexName | OpenSearch index name | bedrock-knowledge-base-index | Any string |
| VectorFieldName | Vector field name | bedrock-knowledge-base-vector | Any string |

## Usage

### 1. Upload Documents

After deployment, upload documents to the S3 bucket:

```bash
# Get the bucket name from stack outputs
BUCKET_NAME=$(aws cloudformation describe-stacks \
  --stack-name my-bedrock-kb \
  --query 'Stacks[0].Outputs[?OutputKey==`S3BucketName`].OutputValue' \
  --output text)

# Upload documents
aws s3 cp my-document.pdf s3://$BUCKET_NAME/documents/
aws s3 cp my-document.txt s3://$BUCKET_NAME/documents/
```

### 2. Sync Data Source

Trigger ingestion of documents into the knowledge base:

```bash
# Get IDs from stack outputs
KB_ID=$(aws cloudformation describe-stacks \
  --stack-name my-bedrock-kb \
  --query 'Stacks[0].Outputs[?OutputKey==`KnowledgeBaseId`].OutputValue' \
  --output text)

DS_ID=$(aws cloudformation describe-stacks \
  --stack-name my-bedrock-kb \
  --query 'Stacks[0].Outputs[?OutputKey==`DataSourceId`].OutputValue' \
  --output text)

# Start ingestion job
aws bedrock-agent start-ingestion-job \
  --knowledge-base-id $KB_ID \
  --data-source-id $DS_ID
```

### 3. Query the Knowledge Base

#### Using AWS CLI

```bash
aws bedrock-agent-runtime retrieve-and-generate \
  --input '{"text": "What is the main topic of the documents?"}' \
  --retrieve-and-generate-configuration '{
    "type": "KNOWLEDGE_BASE",
    "knowledgeBaseConfiguration": {
      "knowledgeBaseId": "'$KB_ID'",
      "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-3-sonnet-20240229-v1:0"
    }
  }'
```

#### Using Python (Boto3)

```python
import boto3

bedrock_agent_runtime = boto3.client('bedrock-agent-runtime', region_name='us-east-1')

response = bedrock_agent_runtime.retrieve_and_generate(
    input={
        'text': 'What is the main topic of the documents?'
    },
    retrieveAndGenerateConfiguration={
        'type': 'KNOWLEDGE_BASE',
        'knowledgeBaseConfiguration': {
            'knowledgeBaseId': KB_ID,
            'modelArn': 'arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-3-sonnet-20240229-v1:0'
        }
    }
)

print(response['output']['text'])
```

#### Using TypeScript (AWS SDK v3)

```typescript
import { BedrockAgentRuntimeClient, RetrieveAndGenerateCommand } from "@aws-sdk/client-bedrock-agent-runtime";

const client = new BedrockAgentRuntimeClient({ region: "us-east-1" });

const command = new RetrieveAndGenerateCommand({
  input: {
    text: "What is the main topic of the documents?"
  },
  retrieveAndGenerateConfiguration: {
    type: "KNOWLEDGE_BASE",
    knowledgeBaseConfiguration: {
      knowledgeBaseId: KB_ID,
      modelArn: "arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-3-sonnet-20240229-v1:0"
    }
  }
});

const response = await client.send(command);
console.log(response.output.text);
```

## Stack Outputs

| Output | Description |
|--------|-------------|
| KnowledgeBaseId | ID of the Knowledge Base |
| KnowledgeBaseArn | ARN of the Knowledge Base |
| DataSourceId | ID of the S3 Data Source |
| S3BucketName | Name of the document bucket |
| OpenSearchCollectionEndpoint | OpenSearch Serverless endpoint |
| KnowledgeBaseRoleArn | IAM Role ARN for the Knowledge Base |

## Configuration Details

### Chunking Strategy

The template uses fixed-size chunking:
- **Max Tokens**: 300 tokens per chunk
- **Overlap**: 20% overlap between chunks

You can modify these in the template under `ChunkingConfiguration`.

### Supported Document Types

The S3 data source supports:
- PDF (.pdf)
- Text (.txt)
- Markdown (.md)
- HTML (.html)
- Microsoft Word (.doc, .docx)
- CSV (.csv)

### Security Features

- S3 bucket with encryption at rest (AES256)
- S3 bucket versioning enabled
- Public access blocked on S3 bucket
- OpenSearch Serverless with encryption policy
- Least-privilege IAM roles

## Customization

### Change Chunking Strategy

Modify the `ChunkingConfiguration` in the template:

```yaml
ChunkingConfiguration:
  ChunkingStrategy: FIXED_SIZE
  FixedSizeChunkingConfiguration:
    MaxTokens: 500  # Increase chunk size
    OverlapPercentage: 10  # Reduce overlap
```

Or use semantic chunking:

```yaml
ChunkingConfiguration:
  ChunkingStrategy: SEMANTIC
  SemanticChunkingConfiguration:
    MaxTokens: 300
    BufferSize: 0
    BreakpointPercentileThreshold: 95
```

### Add Multiple Data Sources

You can add additional data sources by duplicating the `BedrockDataSource` resource with different configurations.

### Change Embedding Model

Update the `EmbeddingModelId` parameter during stack creation or update:
- `amazon.titan-embed-text-v1` (1536 dimensions)
- `amazon.titan-embed-text-v2:0` (1024 dimensions, better performance)
- `cohere.embed-english-v3`
- `cohere.embed-multilingual-v3`

## Monitoring

### Check Ingestion Job Status

```bash
aws bedrock-agent list-ingestion-jobs \
  --knowledge-base-id $KB_ID \
  --data-source-id $DS_ID
```

### View OpenSearch Collection Metrics

Navigate to OpenSearch Serverless in AWS Console to view collection metrics and health.

## Cleanup

```bash
# Empty the S3 bucket first
aws s3 rm s3://$BUCKET_NAME --recursive

# Delete the stack
aws cloudformation delete-stack --stack-name my-bedrock-kb
```

## Cost Considerations

- **OpenSearch Serverless**: Billed per OCU (OpenSearch Compute Unit) hour
- **S3**: Standard storage pricing
- **Bedrock**: Charged per API call and token usage
  - Embedding generation during ingestion
  - Retrieval and generation during queries

## Troubleshooting

### Stack Creation Fails

1. **IAM Permissions**: Ensure you have `CAPABILITY_NAMED_IAM` permission
2. **Bedrock Model Access**: Verify model access is enabled in Bedrock console
3. **Resource Limits**: Check service quotas for OpenSearch Serverless

### Ingestion Job Fails

1. Check S3 bucket permissions
2. Verify document formats are supported
3. Review CloudWatch logs for the ingestion job

### Query Returns No Results

1. Ensure ingestion job completed successfully
2. Verify documents are in the `documents/` prefix
3. Check that the vector index was created in OpenSearch

## Additional Resources

- [AWS Bedrock Documentation](https://docs.aws.amazon.com/bedrock/)
- [OpenSearch Serverless Documentation](https://docs.aws.amazon.com/opensearch-service/latest/developerguide/serverless.html)
- [Bedrock Knowledge Bases Guide](https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html)

## Support

For issues or questions, consult AWS documentation or open a support ticket with AWS Support.