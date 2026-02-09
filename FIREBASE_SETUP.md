# Firebase Setup Guide

## Overview
This application uses Firebase for authentication, database, messaging, and storage features. To enable Firebase functionality, you need to configure your Firebase service account credentials.

## Steps to Enable Firebase

### 1. Create Firebase Project
1. Go to [Firebase Console](https://console.firebase.google.com/)
2. Click "Add project" or select existing project
3. Follow the setup wizard

### 2. Generate Service Account Key
1. In Firebase Console, go to **Project Settings** (gear icon)
2. Navigate to **Service Accounts** tab
3. Click **Generate New Private Key**
4. Save the downloaded JSON file securely

### 3. Configure Application

#### Option A: Use JSON file directly
1. Place your service account JSON file in the `secrets/` directory:
   ```
   secrets/serviceAccountKey.json
   ```

2. Update `.env` file:
   ```env
   SERVICE_ACCOUNT_KEY_PATH=secrets/serviceAccountKey.json
   FIREBASE_PROJECT_ID=your-project-id
   ```

#### Option B: Use base64 encoded file
1. Encode your JSON file to base64:
   ```bash
   # On Linux/Mac
   base64 secrets/serviceAccountKey.json > secrets/serviceAccountKey.b64
   
   # On Windows (PowerShell)
   [Convert]::ToBase64String([IO.File]::ReadAllBytes("secrets\serviceAccountKey.json")) | Out-File secrets\serviceAccountKey.b64
   ```

2. Update `.env` file:
   ```env
   SERVICE_ACCOUNT_KEY_PATH=secrets/serviceAccountKey.b64
   FIREBASE_PROJECT_ID=your-project-id
   ```

### 4. Enable Firebase Services

In Firebase Console, enable the services you need:

#### Authentication
1. Go to **Authentication** → **Sign-in method**
2. Enable desired providers (Email/Password, Google, etc.)

#### Realtime Database
1. Go to **Realtime Database**
2. Click **Create Database**
3. Choose location and security rules
4. Update `.env` with database URL:
   ```env
   FIREBASE_DATABASE_URL=https://your-project-id.firebaseio.com
   ```

#### Cloud Messaging (FCM)
1. Go to **Cloud Messaging**
2. Configure as needed (already enabled by default)

#### Cloud Storage
1. Go to **Storage**
2. Click **Get Started**
3. Choose security rules and location
4. Default bucket: `your-project-id.appspot.com`

## Troubleshooting

### Error: "service account key file not found"
**Solution:** Ensure the file path in `.env` matches the actual file location:
```bash
# Check file exists
ls -la secrets/serviceAccountKey.json

# Or on Windows
dir secrets\serviceAccountKey.json
```

### Error: "invalid character 'e' looking for beginning of value"
**Solution:** This means the credentials file is corrupted or not valid JSON:
1. Download a fresh service account key from Firebase Console
2. Verify the JSON is valid:
   ```bash
   # On Linux/Mac with jq
   cat secrets/serviceAccountKey.json | jq .
   
   # On Windows (PowerShell)
   Get-Content secrets\serviceAccountKey.json | ConvertFrom-Json
   ```

### Error: "permission denied"
**Solution:** Your service account needs proper IAM permissions:
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Navigate to **IAM & Admin** → **IAM**
3. Find your service account (should end with `@*.iam.gserviceaccount.com`)
4. Grant required roles:
   - Firebase Admin SDK Administrator Service Agent
   - Cloud Datastore User (for Realtime Database)
   - Storage Object Admin (for Cloud Storage)

## Running Without Firebase

If you don't need Firebase features, the application will work without credentials. The following features will be disabled:

- ✗ Firebase Authentication (JWT verification)
- ✗ Firebase Realtime Database operations
- ✗ Push notifications via FCM
- ✗ Firebase Storage uploads/downloads
- ✗ Firebase → MongoDB migration
- ✗ Automated Firebase backups (cron jobs)

**Note:** File upload/download still works using local storage even without Firebase.

## Security Best Practices

1. **Never commit credentials to git:**
   ```bash
   # Ensure secrets/ is in .gitignore
   echo "secrets/" >> .gitignore
   ```

2. **Restrict service account permissions:**
   - Only grant minimum required roles
   - Use separate service accounts for dev/staging/production

3. **Rotate keys regularly:**
   - Generate new keys every 90 days
   - Delete old keys from Firebase Console

4. **Use environment variables in production:**
   ```bash
   # Instead of file path, use environment variable
   export GOOGLE_APPLICATION_CREDENTIALS=/path/to/key.json
   ```

## Example Service Account Key Format

Your JSON file should look like this:
```json
{
  "type": "service_account",
  "project_id": "your-project-id",
  "private_key_id": "abc123...",
  "private_key": "-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----\n",
  "client_email": "firebase-adminsdk-xxxxx@your-project-id.iam.gserviceaccount.com",
  "client_id": "123456789...",
  "auth_uri": "https://accounts.google.com/o/oauth2/auth",
  "token_uri": "https://oauth2.googleapis.com/token",
  "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
  "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/..."
}
```

## Additional Resources

- [Firebase Admin SDK Setup](https://firebase.google.com/docs/admin/setup)
- [Service Account Permissions](https://cloud.google.com/iam/docs/service-accounts)
- [Firebase Security Rules](https://firebase.google.com/docs/rules)
