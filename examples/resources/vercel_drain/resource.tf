resource "vercel_project" "example" {
  name = "example-project"
}

# Basic HTTP drain for logs
resource "vercel_drain" "basic_http" {
  name     = "basic-http-logs"
  projects = "all"

  schemas = {
    log = {
      version = "1"
    }
  }

  delivery = {
    type     = "http"
    endpoint = "https://example.com/webhook"
    encoding = "json"
    headers = {
      "Authorization" = "Bearer your-token"
    }
  }
}

# Advanced drain with multiple schemas and sampling
resource "vercel_drain" "advanced" {
  name        = "advanced-multi-schema"
  projects    = "some"
  project_ids = [vercel_project.example.id]
  filter      = "level >= 'info'"

  schemas = {
    log = {
      version = "1"
    }
    trace = {
      version = "1"
    }
    analytics = {
      version = "1"
    }
    speed_insights = {
      version = "1"
    }
  }

  delivery = {
    type        = "http"
    endpoint    = "https://example.com/advanced-drain"
    encoding    = "ndjson"
    compression = "gzip"
    headers = {
      "Authorization" = "Bearer advanced-token"
      "Content-Type"  = "application/x-ndjson"
      "X-Custom"      = "custom-header"
    }
    secret = "your-signing-secret-for-verification"
  }

  sampling = [
    {
      type        = "head_sampling"
      rate        = 0.1
      environment = "production"
    },
    {
      type         = "head_sampling"
      rate         = 0.5
      environment  = "preview"
      request_path = "/api/"
    }
  ]

  transforms = [
    {
      id = "transform-filter-pii"
    },
    {
      id = "transform-enrich-context"
    }
  ]
}

# OTLP HTTP drain for traces
resource "vercel_drain" "otlp_traces" {
  name     = "jaeger-traces"
  projects = "all"

  schemas = {
    trace = {
      version = "1"
    }
  }

  delivery = {
    type     = "otlphttp"
    endpoint = "https://jaeger.example.com/api/traces"
    encoding = "proto"
    headers = {
      "Authorization" = "Bearer jaeger-token"
    }
  }

  sampling = [
    {
      type = "head_sampling"
      rate = 0.01 # 1% sampling for traces
    }
  ]
}

# ClickHouse drain for analytics
resource "vercel_drain" "clickhouse_analytics" {
  name     = "clickhouse-analytics"
  projects = "all"

  schemas = {
    analytics = {
      version = "1"
    }
  }

  delivery = {
    type     = "clickhouse"
    endpoint = "https://clickhouse.example.com:8443"
    table    = "vercel_analytics"
    encoding = "json"
    headers = {
      "Authorization" = "Basic dXNlcjpwYXNzd29yZA=="
    }
  }
}

