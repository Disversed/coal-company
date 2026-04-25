### Mini-game "Coal company"
A simple short game on Golang written as REST API application (maybe RESTful because that is my learning project and I could make some logical mistakes) with the help of standard Golang net/http package and github.com/gorilla/mux library (for better routing).

### Gameplay commands
- /company (GET) : Actual information about company (balance, how many and what miners have been hired, etc.) 
- /company/finish (TRACE, because I didn't find any standard method that suited this option) : If all conditions are met this option will end your game session (you must buy all available equipment to end a session)
- /info/miners (GET) : Basic information about miners available for hiring
- /company/miners (POST) : Hires a new miner (you must send a corresponding JSON)
- /company/miners?class={class_name} (GET) : Returns a JSON representing a list with all working miners (optionally: miners of a specific class)
- /info/equipment (GET) : Basic information about equipment available for purchasing
- /company/equipment (POST) : Purchasing selected by JSON equipment if your company has enough currency 
- /company/equipment?purchased={true/false} (GET) : Information about purchased/unpurchased equipment