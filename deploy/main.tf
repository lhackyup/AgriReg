# AgriReg - Terraform AWS Deployment Draft
# Solves standard serverless cloud container execution using ECS Fargate and RDS PostgreSQL

terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

variable "aws_region" {
  default = "eu-west-1"
}

# 1. VPC & Networking Setup
resource "aws_vpc" "main" {
  cidr_block           = "10.0.0.0/16"
  enable_dns_hostnames = true
}

resource "aws_subnet" "public_a" {
  vpc_id            = aws_vpc.main.id
  cidr_block        = "10.0.1.0/24"
  availability_zone = "${var.aws_region}a"
}

resource "aws_subnet" "public_b" {
  vpc_id            = aws_vpc.main.id
  cidr_block        = "10.0.2.0/24"
  availability_zone = "${var.aws_region}b"
}

# 2. Database (Amazon RDS PostgreSQL)
resource "aws_db_instance" "postgres" {
  allocated_storage    = 20
  engine               = "postgres"
  engine_version       = "15"
  instance_class       = "db.t4g.micro" # Cost-efficient Arm-based instance
  db_name              = "agrireg"
  username             = "agrireg_admin"
  password             = "SecurePasswordChangeMe123"
  parameter_group_name = "default.postgres15"
  skip_final_snapshot  = true
  publicly_accessible  = false
}

# 3. ECS Fargate Cluster
resource "aws_ecs_cluster" "cluster" {
  name = "agrireg-cluster"
}

# 4. ECS Task Definition for App Container
resource "aws_ecs_task_definition" "app" {
  family                   = "agrireg-app"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = "256"
  memory                   = "512"

  container_definitions = jsonencode([
    {
      name      = "agrireg-app"
      image     = "agrireg-app:latest" # Pull from ECR or Docker Hub
      essential = true
      portMappings = [
        {
          containerPort = 8080
          hostPort      = 8080
        }
      ]
      environment = [
        { name = "DB_HOST", value = aws_db_instance.postgres.address },
        { name = "DB_PORT", value = "5432" },
        { name = "DB_USER", value = aws_db_instance.postgres.username },
        { name = "DB_PASSWORD", value = aws_db_instance.postgres.password },
        { name = "DB_NAME", value = aws_db_instance.postgres.db_name },
        { name = "PORT", value = "8080" }
      ]
    }
  ])
}

# 5. ECS Fargate Service
resource "aws_ecs_service" "app_service" {
  name            = "agrireg-service"
  cluster         = aws_ecs_cluster.cluster.id
  task_definition = aws_ecs_task_definition.app.arn
  desired_count   = 1
  launch_type     = "FARGATE"

  network_configuration {
    subnets          = [aws_subnet.public_a.id, aws_subnet.public_b.id]
    assign_public_ip = true
  }
}
