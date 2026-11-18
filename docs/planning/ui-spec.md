

# UI specifications for the Waterman Admin & Technician Frontend (SvelteKit)

## General Layout
```








               ┌─────────────────┬────────────────────────────────────┐
               │ Waterman BOLIVIA│                                    │
               │ USERNAME (admin)│                                    │
               │                 │                                    │
               │• Item 1         │                                    │
               │• Item 2         │                                    │
               │• Item 3         │                                    │
               │• Item 4         │                                    │
               │• Item 5         │                                    │
               │                 │                                    │
               │                 │                                    │
               │                 │                                    │
               │                 │                                    │
               │                 │                                    │
               │                 │                                    │
               └─────────────────┴────────────────────────────────────┘
```
The general layout is composed of a sidebar on the left and a main content area on the right. The sidebar contains the application title, the username of the logged-in user, and a list of navigation items. The main content area is where the different pages and components will be displayed based on the selected navigation item.


# CSS Styling and Framework

The frontend will use bootstrap for styling and layout. 
`<style>` tags will be used strictly when necessary. 

The main colour palette is the following:
Primary: #95dfff
secondary: #3994b6
others: #64b1e8, #66dffe, #c3faff
contrast: #ffffff, #000000, #818487ff