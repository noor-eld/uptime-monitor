# Uptime monitor

Uptime and incident monitoring platform.

## Version 1
- Check a list of websites on a schedule and record response times.
- Open an incident when a site goes down; close it on recovery.
- Send email alerts.
- Show a public status page.
- Only the owner can manage sites and incidents. Public sign-ups may come later: don't build them now.

## Stack
Go, AWS serverless (Lambda and a managed database), Terraform, GitHub Actions.
Database: not yet chosen.

## How we work
- Explain the plan and reasoning before making changes.
- One GitHub issue per task, with its own branch and a small pull request into `main`.
- Write tests with every feature.

## Cost: zero or near zero
- Ask before creating cloud resources or doing anything that could cost money. This includes `terraform apply` and CI workflows that deploy.
- Give the expected cost when asking.
- Watch for common charges: NAT Gateways, always-on databases, Secrets Manager, unlimited log retention.

## Security: the repo will be public
- Never commit secrets, including in tests, examples and commit history.
- Keep Terraform state, `.tfvars` and `.env` files out of git.
- GitHub Actions should reach AWS through OIDC, not stored access keys.
