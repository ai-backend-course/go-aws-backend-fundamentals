# Go + AWS Serverless Backend (Lambda, DynamoDB, SQS)

This project is a small Go backend built to demonstrate core cloud-native backend concepts using AWS.

It runs as an AWS Lambda function, stores data in DynamoDB, and sends messages to SQS for asynchronous processing.

The goal of this project is to show clean Go structure, basic AWS service integration, and safe backend design for cloud environments.

---

## What This Service Does

1. Receives an HTTP request (via API Gateway)
2. Validates the request input
3. Stores the data in DynamoDB
4. Sends a message to SQS for background processing
5. Returns a response immediately

The service is designed to be stateless and safe to restart at any time.

---

## Why This Design

* **AWS Lambda**
  Used to run the Go service without managing servers. The function is stateless and can scale automatically.

* **DynamoDB**
  Used to persist data safely before triggering any background work. This prevents data loss if the system fails.

* **SQS**
  Used to decouple background processing from the request lifecycle so the API remains fast and reliable.

* **Stateless Architecture**
  The service does not rely on in-memory state. All important data is stored externally so restarts are safe.

---

## Project Structure

```
cmd/
  lambda/
    main.go        # Lambda entry point
internal/
  handler/         # Request handling and validation
  service/         # Business logic
  aws/             # AWS service clients (DynamoDB, SQS)
```

Each layer has a single responsibility to keep the code easy to understand and test.

---

## Error Handling & Failures

* If DynamoDB fails, the request fails and no background message is sent
* If SQS fails, the data is still stored in DynamoDB and can be retried later
* Errors are returned explicitly and are not hidden

This prevents partial or inconsistent state.

---

## AWS Services Used

* AWS Lambda
* Amazon DynamoDB
* Amazon SQS
* AWS IAM (least-privilege permissions)

---

## Purpose of This Project

This project is intentionally small.

It is meant to demonstrate:

* Go backend fundamentals
* Basic AWS service integration
* Clean separation of concerns
* Cloud-native and failure-aware design

It is not intended to be a full production system.

---

## Notes

This repository does not include live AWS credentials or a deployed API.
The focus is on code structure, design decisions, and understanding of backend concepts.
