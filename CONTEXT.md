# steam-pick

A CLI tool that recommends unplayed games from a user's Steam library, using playtime history to build a taste profile and rank candidates.

## Language

### Steam identity

**SteamID64**: The numeric 64-bit identifier for a Steam account (e.g. `76561198000000000`).
_Avoid_: user ID, account ID, Steam ID

**Vanity URL**: The human-readable username segment in a Steam profile URL (e.g. `steamcommunity.com/id/{vanity}`).
_Avoid_: username, Steam name, handle

### Library and games

**Library**: The user's full collection of owned Steam games, regardless of playtime.
_Avoid_: collection, inventory, games list

**Sync**: The act of fetching the current Library from the Steam API and persisting it to the local database.
_Avoid_: import, update, refresh

**Unplayed Game**: A game in the Library with zero minutes of recorded playtime.
_Avoid_: new game, untouched game

**Backlog**: Games in the Library with fewer than 2 hours of playtime — started but barely touched.
_Avoid_: queue, wishlist, to-play list

**Enrichment**: The act of fetching store metadata (genres, description, tags) for Library games from external APIs and persisting it.
_Avoid_: sync (reserved for Library fetch), metadata fetch

### Selection

**Pick**: A single randomly selected Unplayed Game, chosen without reference to the Taste Profile.
_Avoid_: recommendation (that's profile-driven)

**Taste Profile**: A ranked map of genre preferences derived from the user's playtime history, weighted by recency decay.
_Avoid_: preferences, genre scores, user model

**Recommendation**: A game from the Backlog ranked by its match to the Taste Profile.
_Avoid_: pick (that's random), suggestion
