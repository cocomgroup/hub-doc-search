# AWS Bedrock Knowledge Base - Svelte + TypeScript Application

A modern, interactive web application for querying AWS Bedrock Knowledge Bases built with Svelte and TypeScript.

## Features

- 🎯 **Dual Modes**: Chat mode for conversational AI and Retrieve mode for document search
- 💬 **Real-time Chat**: Interactive chat interface with citation support
- 🔍 **Document Search**: Semantic search with relevance scoring
- 📱 **Responsive Design**: Works on desktop, tablet, and mobile
- 🎨 **Modern UI**: Beautiful gradient design with smooth animations
- 🔐 **Secure**: Support for AWS Cognito authentication
- ⚡ **Fast**: Built with Vite for lightning-fast development and builds

## Architecture

```
┌─────────────────────────────────────────┐
│                                         │
│  Svelte + TypeScript Frontend           │
│  (Browser)                              │
│                                         │
└──────────────┬──────────────────────────┘
               │
               │ AWS SDK v3
               │ (with Cognito credentials)
               ▼
┌─────────────────────────────────────────┐
│                                         │
│  AWS Bedrock Agent Runtime              │
│  - RetrieveAndGenerate API              │
│  - Retrieve API                         │
│                                         │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│                                         │
│  Bedrock Knowledge Base                 │
│  - OpenSearch Serverless                │
│  - S3 Document Storage                  │
│                                         │
└─────────────────────────────────────────┘
```

## Prerequisites

1. **AWS Account** with Bedrock access enabled
2. **Knowledge Base** deployed (use the CloudFormation template)
3. **Node.js** 18+ and npm/pnpm/yarn
4. **AWS Credentials** configured (see Authentication section)

## Installation

```bash
# Clone or extract the files
cd bedrock-knowledge-base-svelte

# Install dependencies
npm install
# or
pnpm install
# or
yarn install
```

## Project Structure

```
bedrock-knowledge-base-svelte/
├── src/
│   ├── lib/
│   │   ├── BedrockKnowledgeBase.svelte  # Main KB component
│   │   └── bedrock-service.ts           # AWS SDK service wrapper
│   ├── App.svelte                       # Root component
│   ├── main.ts                          # Application entry point
│   └── app.css                          # Global styles
├── index.html                           # HTML entry point
├── vite.config.ts                       # Vite configuration
├── tsconfig.json                        # TypeScript configuration
├── svelte.config.js                     # Svelte configuration
└── package.json                         # Dependencies
```

## Authentication Setup

### Option 1: Development (Local AWS Credentials)

For local development, ensure AWS credentials are configured:

```bash
# Configure AWS CLI
aws configure

# Or set environment variables
export AWS_ACCESS_KEY_ID=your_access_key
export AWS_SECRET_ACCESS_KEY=your_secret_key
export AWS_REGION=us-east-1
```

**Note**: This approach works only in Node.js/backend environments, not in the browser.

### Option 2: Production (Cognito Identity Pool)

For browser-based applications, use AWS Cognito Identity Pool:

#### Step 1: Create Cognito Identity Pool

```bash
# Create identity pool with AWS CLI
aws cognito-identity create-identity-pool \
  --identity-pool-name BedrockKnowledgeBaseUsers \
  --allow-unauthenticated-identities \
  --region us-east-1
```

#### Step 2: Configure IAM Role

Create an IAM role for the identity pool with this policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:Retrieve",
        "bedrock:RetrieveAndGenerate"
      ],
      "Resource": "*"
    }
  ]
}
```

#### Step 3: Attach Role to Identity Pool

```bash
aws cognito-identity set-identity-pool-roles \
  --identity-pool-id "us-east-1:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" \
  --roles unauthenticated=arn:aws:iam::ACCOUNT_ID:role/Cognito_BedrockKBUnauth_Role
```

#### Step 4: Configure Application

Enter the Identity Pool ID in the application's configuration screen.

### Option 3: Backend Proxy (Recommended for Production)

Create a backend API that handles AWS authentication and proxies requests:

```typescript
// Example Express.js proxy
app.post('/api/bedrock/query', async (req, res) => {
  const { query, knowledgeBaseId } = req.body;
  
  // Use server-side AWS credentials
  const client = new BedrockAgentRuntimeClient({
    region: 'us-east-1',
    credentials: {
      accessKeyId: process.env.AWS_ACCESS_KEY_ID,
      secretAccessKey: process.env.AWS_SECRET_ACCESS_KEY,
    },
  });
  
  // Forward request to Bedrock
  // Return response to client
});
```

Update `bedrock-service.ts` to call your backend instead of AWS SDK directly.

## Development

```bash
# Start development server
npm run dev

# Open http://localhost:3000
```

The application will:
1. Show a configuration screen
2. Ask for Knowledge Base ID and AWS region
3. Optionally ask for Cognito Identity Pool ID
4. Connect to your Knowledge Base
5. Enable chat and search functionality

## Building for Production

```bash
# Build the application
npm run build

# Preview the production build
npm run preview
```

The built files will be in the `dist/` directory, ready to deploy to:
- AWS S3 + CloudFront
- Vercel
- Netlify
- Any static hosting service

## Deployment

### Deploy to AWS S3 + CloudFront

```bash
# Build the app
npm run build

# Create S3 bucket
aws s3 mb s3://my-bedrock-kb-app

# Upload files
aws s3 sync dist/ s3://my-bedrock-kb-app --delete

# Create CloudFront distribution (optional)
aws cloudfront create-distribution \
  --origin-domain-name my-bedrock-kb-app.s3.amazonaws.com
```

### Deploy to Vercel

```bash
npm install -g vercel
vercel
```

### Deploy to Netlify

```bash
npm install -g netlify-cli
netlify deploy --prod
```

## Usage

### Chat Mode

1. Select "Chat Mode" at the top
2. Type your question in the input field
3. Press Enter or click Send
4. View the AI-generated answer with source citations
5. Continue the conversation with follow-up questions

### Retrieve Mode

1. Select "Retrieve Mode" at the top
2. Enter keywords to search for
3. View ranked documents with relevance scores
4. See document sources and excerpts

### Settings

- **Max Results**: Number of documents to retrieve (1-20)
- **Model**: Choose between Claude 3 models (Opus, Sonnet, Haiku)

## Component API

### BedrockKnowledgeBase Component

```svelte
<script>
  import BedrockKnowledgeBase from './lib/BedrockKnowledgeBase.svelte';
</script>

<BedrockKnowledgeBase
  knowledgeBaseId="YOUR_KB_ID"
  region="us-east-1"
  modelId="anthropic.claude-3-sonnet-20240229-v1:0"
/>
```

**Props:**
- `knowledgeBaseId` (required): Your Bedrock Knowledge Base ID
- `region` (optional): AWS region, default: 'us-east-1'
- `modelId` (optional): Foundation model to use

### BedrockKnowledgeBaseService

```typescript
import { BedrockKnowledgeBaseService } from './lib/bedrock-service';

const service = new BedrockKnowledgeBaseService({
  region: 'us-east-1',
  knowledgeBaseId: 'YOUR_KB_ID',
  identityPoolId: 'YOUR_COGNITO_POOL_ID', // Optional
});

// Retrieve documents only
const results = await service.retrieve('search query', {
  maxResults: 5,
  minScore: 0.7,
});

// Retrieve and generate answer
const response = await service.retrieveAndGenerate('What is...?', {
  modelId: 'anthropic.claude-3-sonnet-20240229-v1:0',
  maxResults: 5,
});
```

## Customization

### Styling

The application uses scoped CSS in Svelte components. Modify styles in:
- `src/App.svelte` - Main app layout and configuration screen
- `src/lib/BedrockKnowledgeBase.svelte` - Chat and retrieve UI
- `src/app.css` - Global styles

### Branding

Update the header in `src/App.svelte`:

```svelte
<header>
  <h1>🤖 Your Company Knowledge Base</h1>
  <p class="subtitle">Your custom tagline</p>
</header>
```

### Adding Features

The modular architecture makes it easy to add features:

1. **File Upload**: Add S3 upload functionality
2. **Multi-KB Support**: Support multiple knowledge bases
3. **User Authentication**: Integrate with your auth system
4. **Analytics**: Track usage and queries
5. **Export**: Export chat history to PDF/JSON

## Troubleshooting

### CORS Errors

If you see CORS errors in the browser console:
- **Solution 1**: Use Cognito Identity Pool (recommended)
- **Solution 2**: Create a backend proxy
- **Solution 3**: Enable CORS on your AWS resources (not recommended)

### Authentication Errors

```
UnrecognizedClientException: The security token included in the request is invalid
```

- Verify AWS credentials are configured correctly
- Check IAM role permissions
- Ensure Cognito Identity Pool is set up properly

### Knowledge Base Not Found

```
ResourceNotFoundException: Knowledge base not found
```

- Verify the Knowledge Base ID is correct
- Ensure you're using the correct AWS region
- Check that the Knowledge Base exists in your account

### No Results Returned

- Verify documents have been uploaded to S3
- Check that an ingestion job has completed successfully
- Lower the minimum relevance score threshold

## Performance Optimization

### Lazy Loading

The AWS SDK is large. For better performance:

```typescript
// Dynamic imports
const { BedrockAgentRuntimeClient } = await import(
  '@aws-sdk/client-bedrock-agent-runtime'
);
```

### Caching

Implement caching for repeated queries:

```typescript
const cache = new Map();

async function cachedRetrieve(query: string) {
  if (cache.has(query)) {
    return cache.get(query);
  }
  const result = await service.retrieve(query);
  cache.set(query, result);
  return result;
}
```

## Security Best Practices

1. **Never expose AWS credentials in client-side code**
2. **Use Cognito Identity Pool with unauthenticated access only for demos**
3. **Implement proper authentication for production**
4. **Use least-privilege IAM policies**
5. **Enable CloudWatch logging for auditing**
6. **Implement rate limiting**
7. **Sanitize user inputs**

## Contributing

Feel free to extend this application with additional features:
- Multi-language support
- Dark mode toggle
- Advanced filtering options
- Document preview
- Voice input
- Export functionality

## License

MIT License - feel free to use this in your projects.

## Support

For issues related to:
- **AWS Bedrock**: [AWS Support](https://aws.amazon.com/support/)
- **This Application**: Check AWS documentation or create an issue
- **Svelte**: [Svelte Discord](https://svelte.dev/chat)

## Resources

- [AWS Bedrock Documentation](https://docs.aws.amazon.com/bedrock/)
- [AWS SDK for JavaScript v3](https://docs.aws.amazon.com/AWSJavaScriptSDK/v3/latest/)
- [Svelte Documentation](https://svelte.dev/docs)
- [TypeScript Documentation](https://www.typescriptlang.org/docs/)
- [Vite Documentation](https://vitejs.dev/)