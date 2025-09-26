# CI/CD Setup Guide

## 🚀 **Automated Deployment**

Push to main branch → Tests run → Build image → Deploy automatically!

## 📋 **Quick Setup**

### 1. **Choose Your Deployment Target**

Set this in your GitHub repository settings under **Settings > Secrets and variables > Actions > Variables**:

- **Variable Name**: `DEPLOYMENT_TARGET`
- **Value**: Choose one:
  - `kubernetes` - for Kubernetes deployment
  - `swarm` - for Docker Swarm deployment  
  - `cloudrun` - for Google Cloud Run deployment

### 2. **Configure Required Secrets**

Based on your deployment target, add these secrets in **Settings > Secrets and variables > Actions > Secrets**:

#### **For Kubernetes Deployment**
```bash
# Get your kubeconfig and encode it
cat ~/.kube/config | base64 -w 0

# Add to GitHub Secrets:
KUBE_CONFIG: <base64-encoded-kubeconfig>
```

#### **For Docker Swarm Deployment**
```bash
# Generate SSH key for swarm access
ssh-keygen -t rsa -b 4096 -f swarm-key

# Add public key to your swarm manager
ssh-copy-id -i swarm-key.pub user@swarm-manager-ip

# Add to GitHub Secrets:
SWARM_SSH_KEY: <private-key-content>
SWARM_HOST: user@swarm-manager-ip
```

#### **For Google Cloud Run Deployment**
```bash
# Create service account with Cloud Run permissions
gcloud iam service-accounts create github-actions
gcloud projects add-iam-policy-binding PROJECT_ID \
  --member="serviceAccount:github-actions@PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/run.admin"

# Generate key and encode
gcloud iam service-accounts keys create key.json \
  --iam-account=github-actions@PROJECT_ID.iam.gserviceaccount.com
cat key.json | base64 -w 0

# Add to GitHub Secrets:
GCP_SA_KEY: <base64-encoded-service-account-json>
GCP_PROJECT_ID: your-gcp-project-id
```

### 3. **Optional: Set GCP Region**
If using Google Cloud Run, you can set a custom region:

- **Variable Name**: `GCP_REGION`
- **Value**: `us-central1`, `europe-west1`, etc. (defaults to `us-central1`)

## 🔧 **How It Works**

### **Trigger**
```bash
git add .
git commit -m "Add new feature"
git push origin main  # 🚀 This triggers the deployment!
```

### **What Happens Automatically**
1. **Tests Run**: Go tests + database integration tests
2. **Image Built**: Docker image with your latest code
3. **Registry Push**: Image tagged with commit SHA and pushed
4. **Deployment**: Updates your production environment
5. **Health Checks**: Verifies deployment success
6. **Notification**: Success/failure status

### **Monitor Progress**
- Go to your GitHub repository
- Click the **Actions** tab
- Watch the deployment pipeline in real-time

## 🛠️ **Testing the Setup**

### **Check Configuration**
```bash
# Run this to see what secrets you need
make setup-cicd
```

### **Test Deployment**
```bash
# Make a small change and push
echo "# Test deployment" >> README.md
git add README.md
git commit -m "Test automated deployment"
git push origin main

# Watch in GitHub Actions tab
```

## 🔍 **Troubleshooting**

### **Common Issues**

1. **Missing Secrets**
   - Check GitHub repository settings
   - Ensure all required secrets are set
   - Verify secret names match exactly

2. **Kubernetes Connection Failed**
   - Verify KUBE_CONFIG is base64 encoded correctly
   - Check if kubeconfig has the right permissions
   - Test locally: `kubectl get pods -n real-estate`

3. **Docker Swarm SSH Failed**
   - Verify SSH key has no passphrase
   - Check SWARM_HOST format: `user@ip-address`
   - Test locally: `ssh user@swarm-manager-ip`

4. **Google Cloud Run Auth Failed**
   - Verify service account has Cloud Run Admin role
   - Check GCP_PROJECT_ID is correct
   - Ensure service account key is valid

### **Debug Commands**

```bash
# Check if image was built successfully
docker pull ghcr.io/your-username/your-repo:main-<commit-sha>

# Test Kubernetes deployment locally
kubectl apply -f k8s/

# Test Docker Swarm stack locally  
docker stack deploy -c docker-stack.yml real-estate

# Test Cloud Run deployment locally
gcloud run deploy real-estate-api --source .
```

## 🎯 **Best Practices**

### **Branch Protection**
Set up branch protection on main:
1. Go to **Settings > Branches**
2. Add rule for `main` branch
3. Enable "Require status checks to pass"
4. Select your deployment workflow

### **Environment Secrets**
For multiple environments (staging/production):
```yaml
# Use GitHub Environments
environment: production
# Requires approval for production deployments
```

### **Rollback Strategy**
```bash
# If deployment fails, the pipeline automatically stops
# To manual rollback Kubernetes:
kubectl rollout undo deployment/real-estate-api -n real-estate

# To rollback Docker Swarm:
docker service rollback real-estate_api
```

### **Monitoring**
Set up alerts for:
- Deployment failures
- Application health check failures
- High error rates after deployment

## 🚀 **You're Ready!**

Once configured, your deployment workflow is:

```bash
# 1. Develop locally
make up
# ... make changes ...
make down

# 2. Push to production
git add .
git commit -m "New feature"  
git push origin main

# 3. ☕ Grab coffee while CI/CD deploys automatically!
```

No more manual deployments needed! 🎉