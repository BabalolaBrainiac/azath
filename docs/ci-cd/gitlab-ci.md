---
description: Integrate Azath with GitLab CI for automated secret scanning in your CI/CD pipeline.
keywords: gitlab ci secret scanner, azath gitlab, ci cd security, automated secret detection
---

# GitLab CI Integration

Integrate Azath into your GitLab CI pipelines for automated secret scanning on every commit and merge request.

## Quick Start

Add to `.gitlab-ci.yml`:

```yaml
secret_scan:
  image: azathsh/azath:latest
  script:
    - azath scan-all --summary
```

## Complete Examples

### Basic Scan

```yaml
# .gitlab-ci.yml
stages:
  - test
  - security

secret_scan:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath scan-all --summary
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
    - if: $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH
```

### With Custom Configuration

```yaml
secret_scan:
  stage: security
  image: azathsh/azath:latest
  before_script:
    - cat $AZATH_CONFIG > .azath.yml
  script:
    - azath scan-all --strict
  variables:
    AZATH_CONFIG: |
      ignore:
        - "**/test/**"
      allowlist:
        - "sk-example"
```

### Docker-in-Docker Alternative

```yaml
secret_scan:
  stage: security
  image: docker:latest
  services:
    - docker:dind
  script:
    - docker run --rm -v $(pwd):/scan azathsh/azath:latest scan-all /scan
```

## Advanced Configurations

### Merge Request Pipeline

```yaml
secret_scan_mr:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath scan-all --summary
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
  artifacts:
    reports:
      junit: azath-results.xml
    paths:
      - azath-results.json
```

### Scheduled Deep Scan

```yaml
# .gitlab-ci.yml
scheduled_scan:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath scan-all --hidden --depth 5 > full-scan-report.txt
  artifacts:
    paths:
      - full-scan-report.txt
    expire_in: 30 days
  rules:
    - if: $CI_PIPELINE_SOURCE == "schedule"
```

### Monorepo Scan

```yaml
secret_scan:
  stage: security
  image: azathsh/azath:latest
  parallel:
    matrix:
      - SCAN_PATH:
        - packages/frontend
        - packages/backend
        - packages/api
  script:
    - azath scan-all $SCAN_PATH --summary
```

## Pro/Enterprise Integration

### With Cloud Dashboard

```yaml
secret_scan:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath login
    - azath scan-all --push
  variables:
    AZATH_API_KEY: $AZATH_API_KEY
    AZATH_PROJECT_ID: $CI_PROJECT_PATH
```

### Using CI/CD Variables

1. Go to **Settings** → **CI/CD** → **Variables**
2. Add `AZATH_API_KEY` (masked and protected)
3. Use in pipeline:

```yaml
secret_scan:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath login --api-key $AZATH_API_KEY
    - azath scan-all --push --project $CI_PROJECT_PATH
```

## Security Best Practices

### Protect Variables

```yaml
variables:
  AZATH_API_KEY:
    value: ""
    description: "Azath API key for cloud sync"
```

In GitLab UI:
- ✅ Mask the variable
- ✅ Protect the variable (only on protected branches)
- ✅ Hide in job logs

### Required Jobs

In **Settings** → **Merge requests**:
- Enable "Pipelines must succeed"
- Enable "All discussions must be resolved"

### Scan History

```yaml
secret_scan:
  stage: security
  image: azathsh/azath:latest
  script:
    - azath scan-all --format json --output scan-$CI_COMMIT_SHA.json
  artifacts:
    paths:
      - scan-*.json
    expire_in: 90 days
```

## Troubleshooting

### Job Fails on Secrets

This is expected. To see details:

```yaml
secret_scan:
  script:
    - azath scan-all || (cat azath.log && exit 1)
```

### Slow Performance

```yaml
secret_scan:
  script:
    - azath scan-all --ignore "vendor,node_modules,dist"
```

### Permission Issues

```yaml
secret_scan:
  image: azathsh/azath:latest
  before_script:
    - chmod -R 755 .
  script:
    - azath scan-all
```

## See Also

- [GitHub Actions Integration](github-actions.md)
- [Configuration Reference](../configuration.md)
