# Matrix Bot AI Assistant

```http
POST https://yourserver.com/_matrix/client/v3/login
Content-Type: application/json

{
    "type": "m.login.password",
    "identifier": {
        "type": "m.id.user",
        "user": "@user_id:yourserver.com"
    },
    "password": "user_password",
    "device_id": "DEVICE_ID",
    "initial_device_display_name": "Display Name"
}
```