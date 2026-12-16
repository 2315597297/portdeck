# Creating a Custom UI for PortDeck

PortDeck separates its **Headless Go Core** from its **Web UI**. You never need to touch Go or recompile the binary to build or swap in a completely different interface.

## Drop-In Hot Swap (Zero Build Required)

1. Create a folder at `~/.portdeck/ui/<your-theme>/`.
2. Add an `index.html` (and optionally a `theme.json` with `{"name": "...", "description": "..."}`).
3. Load `/sdk/portdeck-sdk.js` inside your HTML:
   ```html
   <script src="/sdk/portdeck-sdk.js"></script>
   <script>
     const deck = PortDeckSDK.createClient();
     deck.subscribe((snapshot) => {
       console.log(snapshot.nodes, snapshot.groups, snapshot.services, snapshot.stats);
     });
   </script>
   ```
4. Open PortDeck → click the Palette icon in the header → switch the active UI to `<your-theme>` (or launch with `portdeck serve --ui-dir ./my-ui`).

## Reference Contract

Point any frontend tooling or assistant at [`ui-contract.json`](../ui-contract.json) (also served live at `http://localhost:19800/api/v1/ui-contract`) and `/sdk/portdeck-sdk.js` for the exact snapshot schema, endpoints, and CSS token names.
