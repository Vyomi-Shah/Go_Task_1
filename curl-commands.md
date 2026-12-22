# cURL tests

Set the base URL to the server address. Start MongoDB and the Go server first. Register, then log in and copy the returned tokens.

## Register

```bash
curl -i -X POST http://localhost:8080/auth/register -H "Content-Type: application/json" -d '{"email":"student@example.com","password":"password123"}'
```

## Login

```bash
curl -i -X POST http://localhost:8080/auth/login -H "Content-Type: application/json" -d '{"email":"student@example.com","password":"password123"}'
```

## Protected task list

```bash
curl -i http://localhost:8080/tasks -H "Authorization: Bearer ACCESS_TOKEN"
```

## Create a task

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -H "Authorization: Bearer ACCESS_TOKEN" -d '{"title":"Learn Go","description":"Complete the backend quest"}'
```

## Refresh tokens

```bash
curl -i -X POST http://localhost:8080/auth/refresh -H "Content-Type: application/json" -d '{"refresh_token":"REFRESH_TOKEN"}'
```

Save the new token pair returned by refresh. The previous refresh token is rotated and should no longer be reused.

## Health and usage metrics

```bash
curl -i http://localhost:8080/health
curl -i http://localhost:8080/metrics
```

## Admin-only route

```bash
curl -i http://localhost:8080/admin -H "Authorization: Bearer ADMIN_ACCESS_TOKEN"
```

## Rate-limit test

Send more than 60 requests to the same task endpoint within one minute from the same IP. The response should be HTTP 429 and include `Retry-After`.
