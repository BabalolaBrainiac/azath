export default function CicdPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">CI/CD Pipeline</h1>
            <p className="text-lg text-gray-300 font-mono">
                Integrate Azath into your CI/CD pipeline for automated secret scanning on every build.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">GitHub Actions</h2>
            <p>
                Create <code className="text-primary">.github/workflows/secrets.yml</code>:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`name: Secret Scan

on:
  push:
    branches: [main, master]
  pull_request:
    branches: [main, master]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Scan for secrets
        run: azath scan-all --strict`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">With Cloud Sync (Pro/Enterprise)</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`- name: Scan with Cloud Sync
  uses: azathsh/azath-action@v1
  with:
    api-key: \${{ secrets.AZATH_API_KEY }}
    project-id: \${{ github.repository }}`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">GitLab CI</h2>
            <p>
                Add to your <code className="text-primary">.gitlab-ci.yml</code>:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`secret-scan:
  stage: test
  image: alpine:latest
  before_script:
    - apk add --no-cache curl
    - curl -sSL https://azath.sh/install.sh | sh
    - export PATH="$HOME/.local/bin:$PATH"
  script:
    - azath scan-all --strict
  rules:
    - if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
    - if: '$CI_COMMIT_BRANCH == "main"'`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">CircleCI</h2>
            <p>
                Add to your <code className="text-primary">.circleci/config.yml</code>:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`version: 2.1

jobs:
  secret-scan:
    docker:
      - image: cimg/base:stable
    steps:
      - checkout
      - run:
          name: Install Azath
          command: curl -sSL https://azath.sh/install.sh | sh
      - run:
          name: Scan for secrets
          command: ~/.local/bin/azath scan-all --strict

workflows:
  security:
    jobs:
      - secret-scan`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Azure DevOps</h2>
            <p>
                Add to your pipeline:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`trigger:
  - main

pool:
  vmImage: 'ubuntu-latest'

steps:
  - script: |
      curl -sSL https://azath.sh/install.sh | sh
      export PATH="$HOME/.local/bin:$PATH"
      azath scan-all --strict
    displayName: 'Secret Scan'`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Jenkins</h2>
            <p>
                Add to your Jenkinsfile:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`pipeline {
    agent any
    
    stages {
        stage('Secret Scan') {
            steps {
                sh '''
                    curl -sSL https://azath.sh/install.sh | sh
                    export PATH="$HOME/.local/bin:$PATH"
                    azath scan-all --strict
                '''
            }
        }
    }
}`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Security Best Practices</h2>
            <ul className="list-disc list-inside space-y-2 ml-4">
                <li>
                    <strong>Fail on secrets</strong> — Always use <code className="text-primary">--strict</code> flag in CI
                </li>
                <li>
                    <strong>Full history</strong> — Use <code className="text-primary">fetch-depth: 0</code> for complete scanning
                </li>
                <li>
                    <strong>Require status checks</strong> — Block merges until scan passes
                </li>
                <li>
                    <strong>Scheduled scans</strong> — Run weekly deep scans for existing secrets
                </li>
                <li>
                    <strong>SARIF output</strong> — Upload results to GitHub Security tab
                </li>
            </ul>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Configuration File</h2>
            <p>
                Commit an <code className="text-primary">.azath.yml</code> to your repository:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`# Ignore test directories
exclude:
  - "**/test/**"
  - "**/tests/**"
  - "**/testdata/**"

# Allowlist test credentials
allowlist:
  - "sk-example-key"
  - "test-token-12345"

# Output for CI
output:
  format: "table"
  color: "never"`}</pre>
            </div>
        </div>
    )
}
