FROM node:18-alpine

# Exposed secrets in Dockerfile - BAD PRACTICE
ENV API_KEY=sk-live-production-api-key-12345678901234567890
ENV DATABASE_PASSWORD=HardcodedDatabasePassword123
ENV JWT_SECRET=JwtSigningSecretInDockerfile

ARG STRIPE_KEY=sk_live_stripe_key_should_not_be_here
ARG GITHUB_TOKEN=ghp_tokenInBuildArg123456789012345678901

WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .

CMD ["npm", "start"]
