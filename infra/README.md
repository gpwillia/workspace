# Infrastructure - AZ Food Trailer

AWS infrastructure for the AZ Food Trailer application using Terraform.

## Architecture Overview

The infrastructure includes:

- **VPC**: Multi-AZ setup with public, private, and database subnets
- **ALB**: Application Load Balancer for HTTPS termination and routing
- **ECS**: Fargate containers for the backend API
- **RDS**: PostgreSQL database with Multi-AZ support
- **ElastiCache**: Redis for caching and sessions
- **S3**: File storage and static website hosting
- **CloudFront**: CDN for frontend assets
- **ACM**: SSL certificates for HTTPS
- **Secrets Manager**: Secure credential storage
- **CloudWatch**: Logging and monitoring

## Prerequisites

1. **AWS CLI**: Configured with appropriate permissions
2. **Terraform**: Version >= 1.0
3. **Domain Name**: Registered domain with Route53 hosted zone

### Required AWS Permissions

The following AWS services require permissions:
- VPC, EC2, ECS, RDS, ElastiCache
- S3, CloudFront, Route53, ACM
- Secrets Manager, CloudWatch, IAM
- Application Load Balancer

## Setup Instructions

### 1. Backend State Configuration

First, create an S3 bucket and DynamoDB table for Terraform state management:

```bash
# Create S3 bucket for state
aws s3 mb s3://az-food-trailer-terraform-state --region us-west-2

# Enable versioning
aws s3api put-bucket-versioning \
  --bucket az-food-trailer-terraform-state \
  --versioning-configuration Status=Enabled

# Create DynamoDB table for state locking
aws dynamodb create-table \
  --table-name terraform-state-lock \
  --attribute-definitions AttributeName=LockID,AttributeType=S \
  --key-schema AttributeName=LockID,KeyType=HASH \
  --provisioned-throughput ReadCapacityUnits=5,WriteCapacityUnits=5 \
  --region us-west-2
```

### 2. Configure Variables

Copy the example variables file and customize:

```bash
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars` with your specific values:

```hcl
domain_name = "your-domain.com"
db_password = "your-secure-database-password"
environment = "prod"
```

### 3. Route53 Hosted Zone

Ensure you have a Route53 hosted zone for your domain:

```bash
aws route53 create-hosted-zone \
  --name your-domain.com \
  --caller-reference $(date +%s)
```

### 4. Deploy Infrastructure

Initialize Terraform:

```bash
terraform init
```

Plan the deployment:

```bash
terraform plan
```

Apply the configuration:

```bash
terraform apply
```

## Important Outputs

After successful deployment, note these key outputs:

- **ECR Repository URL**: For pushing Docker images
- **ALB DNS Name**: For CNAME records
- **Database Endpoint**: For application configuration
- **S3 Bucket Names**: For deployments
- **CloudFront Distribution ID**: For cache invalidation

## Deployment Process

### Backend Application

1. **Build and Push Docker Image**:
   ```bash
   # Get ECR login token
   aws ecr get-login-password --region us-west-2 | \
     docker login --username AWS --password-stdin <ecr-repository-url>
   
   # Build image
   cd ../backend
   docker build -t az-food-trailer-backend .
   
   # Tag and push
   docker tag az-food-trailer-backend:latest <ecr-repository-url>:latest
   docker push <ecr-repository-url>:latest
   ```

2. **Update ECS Service**:
   ```bash
   aws ecs update-service \
     --cluster az-food-trailer-prod-cluster \
     --service az-food-trailer-prod-app \
     --force-new-deployment
   ```

### Frontend Application

1. **Build Frontend**:
   ```bash
   cd ../frontend
   npm run build
   ```

2. **Deploy to S3**:
   ```bash
   aws s3 sync dist/ s3://<frontend-bucket-name>/ --delete
   ```

3. **Invalidate CloudFront Cache**:
   ```bash
   aws cloudfront create-invalidation \
     --distribution-id <distribution-id> \
     --paths "/*"
   ```

## Database Management

### Running Migrations

Connect to the ECS task and run migrations:

```bash
# Get running task ARN
TASK_ARN=$(aws ecs list-tasks \
  --cluster az-food-trailer-prod-cluster \
  --service az-food-trailer-prod-app \
  --query 'taskArns[0]' --output text)

# Execute migration command
aws ecs execute-command \
  --cluster az-food-trailer-prod-cluster \
  --task $TASK_ARN \
  --container app \
  --interactive \
  --command "/app/migrate up"
```

### Database Access

For direct database access, use an EC2 bastion host or RDS Proxy.

## Monitoring & Logging

### CloudWatch Logs

- Application logs: `/aws/ecs/az-food-trailer-prod/app`
- ALB access logs: Stored in S3 bucket
- RDS logs: Available in CloudWatch

### Metrics

Key metrics to monitor:
- ECS CPU/Memory utilization
- RDS connections and query performance
- ALB response times and error rates
- S3 request metrics

## Security Considerations

1. **Secrets Management**: All sensitive data stored in AWS Secrets Manager
2. **Network Security**: Private subnets for application and database tiers
3. **Encryption**: At-rest encryption enabled for RDS, ElastiCache, and S3
4. **SSL/TLS**: HTTPS enforced with ACM certificates
5. **IAM**: Least-privilege access policies

## Cost Optimization

- **RDS**: Use reserved instances for production
- **ECS**: Set appropriate CPU/memory limits
- **S3**: Configure lifecycle policies for log retention
- **CloudWatch**: Set log retention periods
- **ElastiCache**: Use appropriate node sizes

## Backup & Recovery

- **RDS**: Automated backups with 7-day retention
- **S3**: Versioning enabled for critical buckets
- **ECS**: Stateless containers for easy recovery

## Troubleshooting

### Common Issues

1. **ECS Tasks Not Starting**:
   - Check CloudWatch logs for container errors
   - Verify IAM permissions for secrets access
   - Confirm ECR image exists and is accessible

2. **Database Connection Issues**:
   - Verify security group rules
   - Check secrets manager values
   - Confirm VPC and subnet configuration

3. **SSL Certificate Issues**:
   - Ensure Route53 hosted zone exists
   - Verify domain validation records
   - Check ACM certificate status

### Useful Commands

```bash
# View ECS service status
aws ecs describe-services \
  --cluster az-food-trailer-prod-cluster \
  --services az-food-trailer-prod-app

# Check RDS instance status
aws rds describe-db-instances \
  --db-instance-identifier az-food-trailer-prod-postgres

# View recent CloudWatch logs
aws logs tail /aws/ecs/az-food-trailer-prod/app --follow
```

## Cleanup

To destroy the infrastructure:

```bash
terraform destroy
```

**Warning**: This will permanently delete all resources including databases. Ensure you have backups if needed.

## Contributing

When making infrastructure changes:

1. Test changes in a development environment first
2. Run `terraform plan` to review changes
3. Update documentation as needed
4. Consider impact on existing deployments