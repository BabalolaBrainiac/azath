---
description: Complete tutorial for setting up Azath in a Python project with virtual environments, pip, and Poetry.
keywords: python secret scanner, azath python, pip security, poetry security, secure python project
---

# Tutorial: Python Project Setup

Learn how to integrate Azath into your Python projects, whether you use pip, Poetry, or Conda.

## Prerequisites

- Python 3.8+ installed
- pip, Poetry, or Conda
- Git installed

## Quick Start

```bash
# 1. Install Azath
curl -sSL https://azath.sh/install.sh | sh

# 2. Initialize in your project
cd my-python-project
azath init

# 3. Configure for Python
cat > .azath.yml << 'EOF'
ignore:
  - "__pycache__/**"
  - "**/.venv/**"
  - "**/venv/**"
  - "**/*.pyc"
  - "**/tests/**"
  - "**/test_*.py"
  - "**/*_test.py"
EOF
```

## Project Setup by Tool

### pip + venv

```bash
# Create project
mkdir my-project
cd my-project
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# Initialize git
git init

# Initialize Azath
azath init

# Create .gitignore
cat > .gitignore << 'EOF'
# Virtual environment
venv/
.env/

# Python
__pycache__/
*.pyc
*.pyo
*.pyd
.Python

# Environment variables
.env
.env.local

# Azath
.azath-cache/
EOF

# Create .azath.yml
cat > .azath.yml << 'EOF'
ignore:
  - "venv/**"
  - "__pycache__/**"
  - "**/*.pyc"
  - "**/tests/**"
  - "**/test_*.py"
  
allowlist:
  - "your-test-api-key"
EOF
```

### Poetry

```bash
# Create project
poetry new my-project
cd my-project

# Initialize git and Azath
git init
azath init

# Add Azath configuration
cat > .azath.yml << 'EOF'
ignore:
  - ".venv/**"
  - "__pycache__/**"
  - "**/*.pyc"
  - "dist/**"
  - "tests/**"
  - ".pytest_cache/**"
  - ".mypy_cache/**"
  
allowlist:
  - "test-token"
EOF

# Update pyproject.toml for scripts
poetry add --group dev python-dotenv
```

### Conda

```bash
# Create environment
conda create -n my-project python=3.11
conda activate my-project

# Create project structure
mkdir my-project
cd my-project
git init
azath init

# Create .azath.yml
cat > .azath.yml << 'EOF'
ignore:
  - "**/__pycache__/**"
  - "**/.conda/**"
  - "**/envs/**"
  - "tests/**"
  
allowlist:
  - "conda-test-key"
EOF
```

## Environment Variables

### .env File Management

```bash
# .env - DO NOT COMMIT
DATABASE_URL=postgresql://user:pass@localhost/db
API_KEY=sk_live_abc123
SECRET_KEY=django-secret-key-here
```

```bash
# .env.example - Safe to commit
DATABASE_URL=postgresql://user:password@localhost/db
API_KEY=sk_live_your_key_here
SECRET_KEY=your-secret-key-here
```

### Loading in Python

```python
# Using python-dotenv
from dotenv import load_dotenv
import os

load_dotenv()  # Load from .env

# Access variables
api_key = os.getenv("API_KEY")
```

```python
# Using Pydantic Settings (recommended)
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    api_key: str
    database_url: str
    
    class Config:
        env_file = ".env"

settings = Settings()
```

## Django Projects

### settings.py Security

```python
# settings.py
from pathlib import Path
import os
from django.core.management.utils import get_random_secret_key

# ✅ GOOD: Load from environment
SECRET_KEY = os.getenv('SECRET_KEY', get_random_secret_key())

# ✅ GOOD: Database from env
DATABASES = {
    'default': {
        'ENGINE': 'django.db.backends.postgresql',
        'NAME': os.getenv('DB_NAME'),
        'USER': os.getenv('DB_USER'),
        'PASSWORD': os.getenv('DB_PASSWORD'),
    }
}

# ❌ BAD: Hardcoded secrets
# SECRET_KEY = 'django-insecure-abc123'
# PASSWORD = 'my-password-123'
```

### Azath Configuration for Django

```yaml
# .azath.yml
ignore:
  - "venv/**"
  - "__pycache__/**"
  - "**/migrations/**"
  - "**/tests/**"
  - "staticfiles/**"
  - "media/**"
  - ".pytest_cache/**"
  
allowlist:
  - "django-insecure-"  # Development keys
  - "example-key"
```

## Flask Projects

### app.py Security

```python
# app.py
from flask import Flask
import os

app = Flask(__name__)

# ✅ GOOD: Environment variable
app.config['SECRET_KEY'] = os.getenv('SECRET_KEY')
app.config['API_KEY'] = os.getenv('API_KEY')

# ❌ BAD: Hardcoded
# app.config['SECRET_KEY'] = 'hardcoded-secret'
```

## FastAPI Projects

### main.py Security

```python
# main.py
from fastapi import FastAPI
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    database_url: str
    secret_key: str
    api_key: str
    
    class Config:
        env_file = ".env"

settings = Settings()
app = FastAPI()

# Use settings
@app.get("/")
async def root():
    return {"status": "ok", "api_key_set": bool(settings.api_key)}
```

## CI/CD Integration

### GitHub Actions

```yaml
# .github/workflows/security.yml
name: Security

on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Set up Python
        uses: actions/setup-python@v5
        with:
          python-version: '3.11'
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Install dependencies
        run: pip install -r requirements.txt
      
      - name: Scan for secrets
        run: azath scan-all --summary
```

### GitLab CI

```yaml
# .gitlab-ci.yml
secret_scan:
  image: python:3.11-slim
  before_script:
    - curl -sSL https://azath.sh/install.sh | sh
    - export PATH="$HOME/.local/bin:$PATH"
  script:
    - azath scan-all
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
```

## Pre-commit Integration

### With Pre-commit Framework

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/psf/black
    rev: 23.12.0
    hooks:
      - id: black
  
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
```

### With Tox

```ini
# tox.ini
[tox]
envlist = py311, security

[testenv]
deps = pytest
commands = pytest

[testenv:security]
deps = 
commands = 
    curl -sSL https://azath.sh/install.sh | sh
    azath scan-all
```

## Testing with Secrets

### pytest

```python
# conftest.py
import os
import pytest

@pytest.fixture
def mock_api_key(monkeypatch):
    """Fixture for mock API key."""
    monkeypatch.setenv("API_KEY", "test-key-12345")

# test_api.py
def test_api_call(mock_api_key):
    # Test uses mock key, not real secret
    client = APIClient()
    assert client.api_key == "test-key-12345"
```

### Azath Allowlist

```yaml
# .azath.yml
allowlist:
  # Test keys
  - "test-key-12345"
  - "mock-api-key"
  - "fake-secret"
  - "example_.*"
```

## Common Issues

### Virtual Environment Detected

Virtual environments often contain cached packages with test keys:

```yaml
# .azath.yml
ignore:
  - "venv/**"
  - ".venv/**"
  - "env/**"
  - "__pycache__/**"
```

### Pip Cache Issues

```bash
# Clear pip cache
pip cache purge

# Reinstall dependencies
pip install -r requirements.txt --no-cache-dir
```

## Best Practices

1. **Always use virtual environments**
2. **Never commit `.env` files**
3. **Use `python-dotenv` or Pydantic Settings**
4. **Rotate secrets regularly**
5. **Use different keys for dev/staging/prod**

## Summary

Your Python project now has:

- ✅ Virtual environment setup
- ✅ Secret scanning with Azath
- ✅ Environment variable management
- ✅ CI/CD protection
- ✅ Testing with mock secrets

## Next Steps

- [Deploy to production](https://docs.python.org/3/tutorial/)
- [Set up monitoring](../ci-cd/)
- [Configure Pro/Enterprise](../configuration.md)
