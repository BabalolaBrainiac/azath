---
description: Integrate Azath with Azure DevOps for automated secret scanning in your CI/CD pipeline.
keywords: azure devops secret scanner, azath azure pipelines, ci cd security, automated secret detection
---

# Azure DevOps Integration

Integrate Azath into your Azure DevOps pipelines for automated secret scanning.

## Quick Start

Add to `azure-pipelines.yml`:

```yaml
trigger:
  - main
  - develop

pool:
  vmImage: ubuntu-latest

steps:
  - script: |
      curl -sSL https://azath.sh/install.sh | sh
      export PATH="$HOME/.local/bin:$PATH"
      azath scan-all --summary
    displayName: 'Scan for secrets'
```

## Using Docker

```yaml
trigger:
  - main

jobs:
  - job: SecretScan
    pool:
      vmImage: ubuntu-latest
    steps:
      - task: Docker@2
        inputs:
          command: 'run'
          arguments: '--rm -v $(Build.SourcesDirectory):/scan azathsh/azath:latest scan-all /scan'
```

## Complete Examples

### Basic Pipeline

```yaml
# azure-pipelines.yml
trigger:
  - main
  - develop
  - feature/*

pr:
  - main

jobs:
  - job: SecurityScan
    displayName: 'Secret Scan'
    pool:
      vmImage: ubuntu-latest
    steps:
      - checkout: self
        fetchDepth: 0
      
      - script: |
          curl -sSL https://azath.sh/install.sh | sh
          echo "##vso[task.prependpath]$HOME/.local/bin"
        displayName: 'Install Azath'
      
      - script: azath scan-all --summary
        displayName: 'Scan for secrets'
```

### With Configuration File

```yaml
jobs:
  - job: SecretScan
    pool:
      vmImage: ubuntu-latest
    steps:
      - checkout: self
      
      - script: |
          cat > .azath.yml << 'EOF'
          ignore:
            - "**/test/**"
          allowlist:
            - "sk-example-key"
          EOF
        displayName: 'Create config'
      
      - script: |
          curl -sSL https://azath.sh/install.sh | sh
          export PATH="$HOME/.local/bin:$PATH"
          azath scan-all
        displayName: 'Scan'
```

### Multi-Stage Pipeline

```yaml
stages:
  - stage: Security
    displayName: 'Security Checks'
    jobs:
      - job: SecretScan
        displayName: 'Secret Scan'
        pool:
          vmImage: ubuntu-latest
        steps:
          - checkout: self
          
          - script: |
              curl -sSL https://azath.sh/install.sh | sh
              export PATH="$HOME/.local/bin:$PATH"
              azath scan-all --strict
            displayName: 'Scan for secrets'

  - stage: Build
    displayName: 'Build'
    dependsOn: Security
    condition: succeeded()
    jobs:
      - job: Build
        steps:
          - script: echo "Building..."
```

## Pro/Enterprise Integration

### With Variable Group

1. Create a **Variable group** in **Library**:
   - Name: `azath-credentials`
   - Variables: `AZATH_API_KEY` (secret)

2. Use in pipeline:

```yaml
variables:
  - group: azath-credentials

jobs:
  - job: Scan
    pool:
      vmImage: ubuntu-latest
    steps:
      - checkout: self
      
      - script: |
          curl -sSL https://azath.sh/install.sh | sh
          export PATH="$HOME/.local/bin:$PATH"
          azath login --api-key $(AZATH_API_KEY)
          azath scan-all --push
        displayName: 'Scan and push results'
```

### With Azure Key Vault

```yaml
jobs:
  - job: Scan
    pool:
      vmImage: ubuntu-latest
    steps:
      - task: AzureKeyVault@2
        inputs:
          azureSubscription: 'MySubscription'
          KeyVaultName: 'my-keyvault'
          SecretsFilter: 'azath-api-key'
          RunAsPreJob: false
      
      - script: |
          curl -sSL https://azath.sh/install.sh | sh
          export PATH="$HOME/.local/bin:$PATH"
          azath login --api-key $(azath-api-key)
          azath scan-all --push
        displayName: 'Scan with cloud sync'
```

## Troubleshooting

### Permission Denied

```yaml
steps:
  - script: |
      curl -sSL https://azath.sh/install.sh | sh
      chmod +x $HOME/.local/bin/azath
      export PATH="$HOME/.local/bin:$PATH"
      azath scan-all
```

### Windows Agents

```yaml
jobs:
  - job: ScanWindows
    pool:
      vmImage: windows-latest
    steps:
      - powershell: |
          Invoke-WebRequest -Uri https://azath.sh/install.ps1 -OutFile install.ps1
          .\install.ps1
          azath scan-all
```

## See Also

- [GitHub Actions Integration](github-actions.md)
- [GitLab CI Integration](gitlab-ci.md)
