# Azath Security Questionnaire

## Overview

Pre-completed security questionnaire for enterprise prospects. Use this document to accelerate security reviews and compliance evaluations.

---

## Company Information

| Field | Response |
|-------|----------|
| **Company Name** | Azath, Inc. |
| **Product** | Azath Secret Detection Platform |
| **Website** | https://azath.sh |
| **Contact** | security@azath.sh |
| **Data Processing** | United States |
| **Company Type** | Private |
| **Founded** | 2024 |

---

## 1. Information Security Program

### 1.1 Security Organization

| Question | Response |
|----------|----------|
| Do you have a dedicated security team? | Yes. Security function reports to CTO. |
| Is there a CISO or security lead? | Yes, Head of Security. |
| Do you perform regular security training? | Yes, annual for all employees, quarterly for engineering. |
| Do you have a security incident response plan? | Yes, documented and tested annually. |

### 1.2 Compliance Certifications

| Certification | Status | Target Date |
|---------------|--------|-------------|
| SOC 2 Type I | In Progress | Q2 2025 |
| SOC 2 Type II | Planned | Q4 2025 |
| ISO 27001 | Planned | 2026 |
| GDPR | Compliant | Current |

---

## 2. Data Protection

### 2.1 Data Classification

| Data Type | Handling | Encryption |
|-----------|----------|------------|
| **Customer source code** | Never stored or accessed | N/A |
| **Scan results** | Encrypted at rest | AES-256 |
| **User credentials** | Hashed, never stored plaintext | bcrypt |
| **Audit logs** | Encrypted at rest | AES-256 |
| **PII** | Minimal collection | AES-256 |

### 2.2 Data Retention

| Data Type | Retention Period |
|-----------|------------------|
| Scan results (Enterprise) | 90 days (configurable) |
| Scan results (Pro) | 30 days |
| Audit logs | 1 year (Enterprise), 90 days (Pro) |
| User account data | Until account deletion |
| Backup data | 30 days |

### 2.3 Data Deletion

Upon contract termination or customer request:
- All customer data deleted within 30 days
- Backups purged within 90 days
- Written confirmation provided

---

## 3. Access Control

### 3.1 Authentication

| Feature | Availability |
|---------|--------------|
| Multi-factor authentication (MFA) | Required for all staff |
| Single Sign-On (SSO) | Enterprise tier |
| SAML 2.0 | Enterprise tier |
| OAuth 2.0 / OIDC | Enterprise tier |
| SCIM provisioning | Enterprise tier |
| Password policy | Min 12 chars, complexity required |
| Session timeout | 8 hours |

### 3.2 Authorization

| Control | Implementation |
|---------|----------------|
| Role-based access control (RBAC) | Yes, 4 roles: Admin, Manager, Developer, Viewer |
| Principle of least privilege | Enforced |
| Access reviews | Quarterly |
| Privileged access monitoring | Yes, all admin actions logged |

### 3.3 API Security

| Control | Implementation |
|---------|----------------|
| API authentication | OAuth 2.0 bearer tokens |
| API rate limiting | 1000 requests/hour per key |
| API versioning | Supported |
| API key rotation | Recommended 90 days |

---

## 4. Encryption

### 4.1 Encryption in Transit

| Protocol | Implementation |
|----------|----------------|
| TLS | 1.2 minimum, 1.3 preferred |
| Certificate authority | Let's Encrypt / AWS ACM |
| HSTS | Enabled |
| Perfect forward secrecy | Enabled |

### 4.2 Encryption at Rest

| Data Store | Encryption |
|------------|------------|
| Database | AES-256 |
| File storage | AES-256 |
| Backups | AES-256 |
| Key management | AWS KMS / HashiCorp Vault |

### 4.3 Key Management

| Practice | Implementation |
|----------|----------------|
| Key rotation | Annual |
| Key storage | HSM-backed KMS |
| Key access logging | Yes |
| Separation of duties | Yes |

---

## 5. Infrastructure Security

### 5.1 Cloud Infrastructure

| Aspect | Implementation |
|--------|----------------|
| **Cloud provider** | AWS |
| **Regions** | us-east-1, us-west-2, eu-west-1 |
| **Availability** | 99.9% SLA |
| **Data residency** | Configurable (Enterprise) |

### 5.2 Network Security

| Control | Implementation |
|---------|----------------|
| Network segmentation | VPC isolation |
| Firewall rules | Default deny, explicit allow |
| DDoS protection | AWS Shield |
| WAF | AWS WAF |
| VPN for admin access | Required |

### 5.3 Endpoint Security

| Control | Implementation |
|---------|----------------|
| EDR/XDR | CrowdStrike |
| Disk encryption | Required (BitLocker/FileVault) |
| MDM | Jamf (macOS), Intune (Windows) |
| Patch management | Automated within 7 days |

---

## 6. Application Security

### 6.1 Secure Development

| Practice | Implementation |
|----------|----------------|
| Secure SDLC | Yes, security in all phases |
| Code review | Required for all changes |
| Static analysis | Semgrep, CodeQL |
| Dependency scanning | Snyk |
| Secret detection | Azath (dogfooding) |
| Security training | Annual for developers |

### 6.2 Vulnerability Management

| Practice | Implementation |
|----------|----------------|
| Vulnerability scanning | Weekly automated scans |
| Penetration testing | Annual third-party |
| Bug bounty | Planned for 2025 |
| Patch SLA | Critical: 24h, High: 7d, Medium: 30d |

### 6.3 Third-Party Risk

| Practice | Implementation |
|----------|----------------|
| Vendor security reviews | Required for all vendors |
| Subprocessor list | Published at azath.sh/subprocessors |
| Annual re-assessment | Yes |

---

## 7. Incident Response

### 7.1 Incident Response Plan

| Element | Implementation |
|---------|----------------|
| Documented plan | Yes |
| Response team | On-call 24/7 |
| Escalation procedures | Defined |
| Communication plan | Yes |
| Post-incident reviews | Required |

### 7.2 Breach Notification

| Commitment | Timeline |
|------------|----------|
| Initial notification | Within 24 hours of discovery |
| Detailed report | Within 72 hours |
| Root cause analysis | Within 7 days |
| Remediation confirmation | Upon completion |

---

## 8. Business Continuity

### 8.1 Availability

| Metric | Commitment |
|--------|------------|
| Uptime SLA | 99.9% |
| Planned maintenance | <4 hours/month, 48h notice |
| RTO (Recovery Time Objective) | 4 hours |
| RPO (Recovery Point Objective) | 1 hour |

### 8.2 Backup & Recovery

| Practice | Implementation |
|----------|----------------|
| Backup frequency | Continuous replication |
| Backup retention | 30 days |
| Backup testing | Monthly restoration tests |
| Geographic redundancy | Multi-region replication |

---

## 9. Privacy

### 9.1 Data Processing

| Question | Response |
|----------|----------|
| GDPR compliance | Yes |
| CCPA compliance | Yes |
| Data Processing Agreement | Available upon request |
| Subprocessors | Listed at azath.sh/subprocessors |
| Data localization | Configurable (Enterprise) |

### 9.2 User Rights

| Right | Implementation |
|-------|----------------|
| Right to access | Supported |
| Right to deletion | Supported |
| Right to portability | Supported |
| Right to rectification | Supported |

---

## 10. Self-Hosted Option (Enterprise)

For customers requiring on-premise deployment:

| Aspect | Details |
|--------|---------|
| **Deployment model** | Container-based (Docker/Kubernetes) |
| **Air-gapped support** | Yes |
| **Update mechanism** | Offline package or connected |
| **Telemetry** | Optional, customer-controlled |
| **License management** | On-premise license server |
| **Support included** | Yes, with Enterprise subscription |

### Self-Hosted Security

| Control | Implementation |
|---------|----------------|
| No outbound connections required | Yes |
| Customer controls all data | Yes |
| Customer controls update timing | Yes |
| Security patches provided | Within SLA |

---

## 11. Compliance Reports

### Available Documentation

| Document | Availability |
|----------|--------------|
| SOC 2 Type I | Q2 2025 |
| SOC 2 Type II | Q4 2025 |
| Penetration test report | Available under NDA |
| Vulnerability scan results | Available under NDA |
| Subprocessor list | Public |
| Data Processing Agreement | Available upon request |

---

## 12. Contact Information

| Role | Contact |
|------|---------|
| **Security inquiries** | security@azath.sh |
| **Compliance questions** | compliance@azath.sh |
| **Incident reporting** | incident@azath.sh |
| **Privacy requests** | privacy@azath.sh |
| **Emergency contact** | +1-XXX-XXX-XXXX (24/7) |

---

## Security Questionnaire Response Template

For customer-specific questionnaires, use this structure:

```
Dear [Security Team],

Thank you for your interest in Azath. Please find our responses to your 
security questionnaire below.

For any questions marked "See attached," please refer to the corresponding 
section in our security documentation (attached).

For questions requiring additional detail or custom responses, please 
contact us at security@azath.sh.

We are happy to:
• Schedule a security review call
• Provide additional documentation under NDA
• Complete custom security questionnaires
• Participate in your vendor risk assessment process

Best regards,
[Your Name]
[Title]
Azath, Inc.
```

---

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2024-01-15 | Initial version |

---

**Document Classification:** Public  
**Last Updated:** 2024-01-15  
**Next Review:** 2024-04-15
