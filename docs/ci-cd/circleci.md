---
description: Integrate Azath with CircleCI for automated secret scanning in your CI/CD pipeline.
keywords: circleci secret scanner, azath circleci, ci cd security, automated secret detection
---

# CircleCI Integration

Integrate Azath into your CircleCI pipelines for automated secret scanning.

## Quick Start

Add to `.circleci/config.yml`:

```yaml
version: 2.1

jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run: azath scan-all --summary

workflows:
  security:
    jobs:
      - secret-scan
```

## Configuration Examples

### Basic Setup

```yaml
version: 2.1

jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run:
          name: Scan for secrets
          command: azath scan-all --summary

workflows:
  version: 2
  build-and-scan:
    jobs:
      - secret-scan:
          filters:
            branches:
              only:
                - main
                - develop
```

### With Custom Config

```yaml
jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run:
          name: Create config
          command: |
            cat > .azath.yml << 'EOF'
            ignore:
              - "**/test/**"
            allowlist:
              - "sk-example"
            EOF
      - run:
          name: Scan
          command: azath scan-all
```

### Using Orb (Community)

```yaml
version: 2.1

orbs:
  azath: azathsh/azath@1.0.0

workflows:
  security:
    jobs:
      - azath/scan:
          config_file: .azath.yml
```

## Advanced Usage

### Multi-Job Pipeline

```yaml
version: 2.1

jobs:
  test:
    docker:
      - image: cimg/node:18.0
    steps:
      - checkout
      - run: npm test

  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run: azath scan-all --strict

workflows:
  version: 2
  main:
    jobs:
      - secret-scan
      - test:
          requires:
            - secret-scan
```

### Scheduled Scans

```yaml
workflows:
  nightly:
    triggers:
      - schedule:
          cron: "0 0 * * *"
          filters:
            branches:
              only:
                - main
    jobs:
      - secret-scan:
          context: security-context
```

## Pro/Enterprise

```yaml
jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run:
          name: Login and scan
          command: |
            azath login --api-key $AZATH_API_KEY
            azath scan-all --push
```

Add `AZATH_API_KEY` in **Project Settings** → **Environment Variables**.

## Troubleshooting

### Context Deadline Exceeded

```yaml
jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    resource_class: medium+
    steps:
      - checkout
      - run: azath scan-all --summary
```

### Cache Configuration

```yaml
jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - restore_cache:
          keys:
            - azath-cache-{{ .Branch }}
      - run: azath scan-all
      - save_cache:
          paths:
            - .azath-cache
          key: azath-cache-{{ .Branch }}
```

## See Also

- [GitHub Actions Integration](github-actions.md)
- [GitLab CI Integration](gitlab-ci.md)
