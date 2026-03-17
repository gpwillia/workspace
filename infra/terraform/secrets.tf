# Secrets Manager Configuration

# JWT Secret
resource "random_password" "jwt_secret" {
  length  = 64
  special = true
}

resource "aws_secretsmanager_secret" "jwt_secret" {
  name        = "${local.name_prefix}/jwt/secret"
  description = "JWT secret for ${local.name_prefix}"

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-jwt-secret"
  })
}

resource "aws_secretsmanager_secret_version" "jwt_secret" {
  secret_id     = aws_secretsmanager_secret.jwt_secret.id
  secret_string = random_password.jwt_secret.result
}

# Database connection string
resource "aws_secretsmanager_secret" "db_connection" {
  name        = "${local.name_prefix}/database/connection"
  description = "Database connection string for ${local.name_prefix}"

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-db-connection"
  })
}

resource "aws_secretsmanager_secret_version" "db_connection" {
  secret_id = aws_secretsmanager_secret.db_connection.id
  secret_string = "postgresql://${var.db_username}:${var.db_password != "" ? var.db_password : random_password.db_password[0].result}@${aws_db_instance.main.endpoint}:5432/${var.db_name}?sslmode=require"
}

# Redis connection string
resource "aws_secretsmanager_secret" "redis_connection" {
  name        = "${local.name_prefix}/redis/connection"
  description = "Redis connection string for ${local.name_prefix}"

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-redis-connection"
  })
}

resource "aws_secretsmanager_secret_version" "redis_connection" {
  secret_id = aws_secretsmanager_secret.redis_connection.id
  secret_string = "redis://:${random_password.redis_auth_token.result}@${aws_elasticache_replication_group.redis.primary_endpoint_address}:6379"
}

# Application configuration secret
resource "aws_secretsmanager_secret" "app_config" {
  name        = "${local.name_prefix}/app/config"
  description = "Application configuration for ${local.name_prefix}"

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-app-config"
  })
}

resource "aws_secretsmanager_secret_version" "app_config" {
  secret_id = aws_secretsmanager_secret.app_config.id
  secret_string = jsonencode({
    cors_origins = "https://${var.domain_name},https://www.${var.domain_name}"
    log_level    = var.environment == "prod" ? "info" : "debug"
    max_file_size = "10485760"
    upload_path  = "uploads"
  })
}