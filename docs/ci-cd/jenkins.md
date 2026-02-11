---
description: Integrate Azath with Jenkins for automated secret scanning in your CI/CD pipeline.
keywords: jenkins secret scanner, azath jenkins, ci cd security, automated secret detection
---

# Jenkins Integration

Integrate Azath into your Jenkins pipelines for automated secret scanning.

## Quick Start

### Using Docker Agent

```groovy
// Jenkinsfile
pipeline {
    agent {
        docker { image 'azathsh/azath:latest' }
    }
    stages {
        stage('Secret Scan') {
            steps {
                sh 'azath scan-all --summary'
            }
        }
    }
}
```

### Using Scripted Pipeline

```groovy
// Jenkinsfile (Scripted)
node {
    stage('Checkout') {
        checkout scm
    }
    
    stage('Secret Scan') {
        docker.image('azathsh/azath:latest').inside {
            sh 'azath scan-all'
        }
    }
}
```

## Complete Examples

### Declarative Pipeline with Stages

```groovy
// Jenkinsfile
pipeline {
    agent any
    
    options {
        buildDiscarder(logRotator(numToKeepStr: '10'))
        timeout(time: 10, unit: 'MINUTES')
    }
    
    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }
        
        stage('Secret Scan') {
            agent {
                docker { image 'azathsh/azath:latest' }
            }
            steps {
                sh 'azath scan-all --summary'
            }
        }
        
        stage('Build') {
            steps {
                sh 'make build'
            }
        }
        
        stage('Test') {
            steps {
                sh 'make test'
            }
        }
    }
    
    post {
        always {
            cleanWs()
        }
        failure {
            emailext (
                subject: "Security Scan Failed: \${env.JOB_NAME} - \${env.BUILD_NUMBER}",
                body: "Secrets detected! Check console output.",
                recipientProviders: [developers()]
            )
        }
    }
}
```

### With Custom Configuration

```groovy
pipeline {
    agent {
        docker { image 'azathsh/azath:latest' }
    }
    stages {
        stage('Secret Scan') {
            steps {
                writeFile file: '.azath.yml', text: '''
ignore:
  - "**/test/**"
  - "**/*_test.go"
allowlist:
  - "sk-example-key"
'''
                sh 'azath scan-all --strict'
            }
        }
    }
}
```

### Parallel Scanning

```groovy
pipeline {
    agent none
    
    stages {
        stage('Scan') {
            parallel {
                stage('Frontend') {
                    agent {
                        docker { image 'azathsh/azath:latest' }
                    }
                    steps {
                        sh 'azath scan-all frontend/'
                    }
                }
                stage('Backend') {
                    agent {
                        docker { image 'azathsh/azath:latest' }
                    }
                    steps {
                        sh 'azath scan-all backend/'
                    }
                }
            }
        }
    }
}
```

## Pro/Enterprise Integration

### With Credentials

1. Add credential in **Manage Jenkins** → **Manage Credentials**:
   - Kind: Secret text
   - ID: `azath-api-key`

2. Use in pipeline:

```groovy
pipeline {
    agent {
        docker { image 'azathsh/azath:latest' }
    }
    stages {
        stage('Scan') {
            steps {
                withCredentials([string(credentialsId: 'azath-api-key', variable: 'AZATH_API_KEY')]) {
                    sh '''
                        azath login
                        azath scan-all --push
                    '''
                }
            }
        }
    }
}
```

### With Environment Variables

```groovy
pipeline {
    agent {
        docker { 
            image 'azathsh/azath:latest'
            args '-e AZATH_API_KEY=${AZATH_API_KEY}'
        }
    }
    environment {
        AZATH_PROJECT_ID = "${env.JOB_NAME}"
    }
    stages {
        stage('Scan') {
            steps {
                sh 'azath scan-all --push'
            }
        }
    }
}
```

## Freestyle Job

For traditional Jenkins jobs:

1. Create a new **Freestyle project**
2. In **Build** section, add **Execute shell**:

```bash
#!/bin/bash
docker run --rm -v $(pwd):/scan azathsh/azath:latest scan-all /scan
```

## Troubleshooting

### Docker Permission Issues

```groovy
pipeline {
    agent any
    stages {
        stage('Scan') {
            steps {
                sh '''
                    docker run --rm \
                        -v $(pwd):/scan \
                        -u $(id -u):$(id -g) \
                        azathsh/azath:latest \
                        scan-all /scan
                '''
            }
        }
    }
}
```

### Large Repositories

```groovy
pipeline {
    agent {
        docker { 
            image 'azathsh/azath:latest'
            args '-m 2g'
        }
    }
    stages {
        stage('Scan') {
            steps {
                sh 'azath scan-all --summary --ignore "vendor,node_modules"'
            }
        }
    }
}
```

## See Also

- [GitHub Actions Integration](github-actions.md)
- [GitLab CI Integration](gitlab-ci.md)
