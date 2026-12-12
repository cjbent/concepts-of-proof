import requests

class Discord:
    def __init__(self, token: str, api_version: str) -> None: 
        self.token = token
        self.api_version = api_version
        self.headers = {
            'Authorization': self.token,
            'Content-Type': 'application/json'
        }

    def get_user_information(self) -> dict:
        if self.api_version not in ['https://discord.com/api/v9', 'https://discord.com/api/v10']:
            return {'error': 'Invalid API Version'}
        elif self.api_version in ['https://discord.com/api/v9', 'https://discord.com/api/v10']:
            response = requests.get(f'{self.api_version}/users/@me', headers=self.headers)
            if response.status_code == 200:
                return response.json()
            else:
                return {'error': 'Invalid Token'}
        else:
            return {'error': 'An internal error occured'}