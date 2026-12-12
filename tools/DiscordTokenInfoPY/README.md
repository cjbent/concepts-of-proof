# DiscordTokenInfoPY

A Python-based Discord account information lookup utility featuring a GUI built with Tkinter.

## Overview

DiscordTokenInfoPY queries Discord's API using a user-provided authentication token and retrieves associated account information.

The GUI displays account details, including username, display name, email, phone number, verification status, Nitro subscription, and profile picture.

If you're confused where to start, grab the localstorage value of "token" from discord.com in a logged in session. That is the session token to put in the gui text box.

## Features

- **GUI:** Built with Python and Tkinter.
- **Account Lookup:** Retrieves account information through Discord's API.
- **API Version Selection:** Supports Discord API v9 and v10.
- **Data Export:** Supports SQLite database and text-file output.
- **Webhook Integration:** Includes optional Discord webhook notifications.
- **Profile Picture:** Allows opening the retrieved profile picture in a browser.

## Project Structure

| File / Directory | Description |
|---|---|
| `main.py` | Main application and GUI. |
| `components/Discord.py` | Discord API communication. |
| `components/Notify.py` | Discord webhook notification functionality. |
| `components/Save.py` | SQLite and text-file storage. |
| `Assets/` | GUI backgrounds and buttons. |

## Requirements

- Python 3
- `requests`
- `discord.py`
- Tkinter (included with most standard Python installations)

## Disclaimer

For educational purposes and authorized testing only. Authentication tokens are sensitive credentials and should never be shared, transmitted to third parties, or stored without explicit authorization. Webhook functionality can transmit sensitive account information.

---

*DiscordTokenInfoPY — Discord API Information Research.*