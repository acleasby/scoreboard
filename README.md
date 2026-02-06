# Overview

The Scoreboard application is used by one or more parties interested in the ongoing score of a sports game to record and keep up with score changes.  A "session" for a game is established by one user, who was control over that session to define the teams, type of game, game format (quarters, halfs, etc.), and to update the score as the game goes on.  Other users may "subscribe" to that game to receive updates.  Games are shared using a shortened URL format.

# Features

- Games are "hosted" within an application running on a web server.
- Game state is maintained on the server to be shared to users.  Game state persists indefinitely until the server is restarted.
- Game owners have additional controls in their interface to update the game state.
- Game observers receive updates but do not update game state.
- Games end when the owner decides to finalize the game, locking the score.
- Score updates during the game may include incrementing or decrementing the score.
- Game UI should be simple and usable on a mobile device.  Layout should be responsive.  A possible UI screen mockup is shown in (./Sample UI.png).

# Technology

- The game server process is written in Go.
- The web clients use a combination of Vue.js and Typescript.
- Web clients should be served from the Go executable, so that executable offers both game engine APIs as well as serving the game clients/UI.
- Game updates should be sent over Server Sent Events.
