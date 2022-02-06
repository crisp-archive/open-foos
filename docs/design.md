# Design

## Concepts and Models

### Users, Organizations and Players

A user is user of Open-Foos app, who operates the organization he created.
And a user also can create a player to join organizations, which will be shown as `Verified` player.

The scenario is that when a user just organize an event and it's not a real world organization system,
you should create all players by yourself, instead of urging the participants to sign up Open-Foos.

But for a real world organization with regular members, they should better sign up Open-Foos.
They may get benefit from Open-Foos, e.g. Ranking system and statistics data of themselves.

### Events

A player can create an event on behalf of himself or an organization.
Not all players inside an organization are available to create organization event.
Permissions are needed for that.

#### Event Types

- Public: public event which all visitors could see what happened. And the result will be counted in to organization dashboard.
- Private: private event such as training session or something else. The result will either be counted or just leave it there.

#### Game Concepts

- Rounds: some modes of game (e.g. MonsterDYP, Swiss System, Rounds, and etc.) have rounds. A round of games should be played to get a leaderboard. But for other modes (e.g. Elimination), a round is like elimination progress, such as 1/8 finals, semi-finals and so on.
- Matches: a round may contain several matches between two teams (either single or double).
- Sets: a set of plays of a match. You should have won more plays in a limit set, e.g., Bo1, Bo3, Bo5 and even more.
- Plays: the basic game play between two opponents.

### Players and Statistics

Every player has a variety of statistics, which is shown on his profile.
A registered player may choose to hide his detail statistics.

Players statistics of an organization will be shown on organization page, along with player roster.

Event-based statistics will go with events. During an event, everyone is able to view statistics simutaneously. A final statistics will be generated with event result.
