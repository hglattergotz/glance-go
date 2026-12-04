# Recipe tags

Recipe tags lets a person add a tag from the Recipes Tags tab, see it survive a fresh visit, and remove it. A one-character name is rejected. The stored name is lower case.

## Sub-features

- `tags-empty` shows the empty copy before any tag exists.
- `tags-reject-short` keeps the empty list when the name is one character.
- `tags-create` saves a tag and shows its lower-case name with a zero recipe count.
- `tags-persist` shows that tag after a fresh visit to Tags.
- `tags-cancel-edit` opens the editor with a touch swipe and Cancel leaves the name in place.
- `tags-delete` deletes the tag from the confirmation dialog and returns the empty copy.

## How to get to it (user POV)

- Open the management console and choose the `Recipes` tab.
- Choose the `Tags` sub-tab. The page starts on `Import`.
- Choose `+ Add Tag`, type a name, and choose `Add`.
- Drag a tag row left to reach edit and delete. A mouse click does not reveal them.

## Driving it with verify-glance

Preconditions:

- `verify-glance doctor` prints `environment production`, `database ok`, and a final line `ok`.
- `verify-glance tags` prints nothing.

- **Open Tags.** Run `verify-glance browser start` and `verify-glance browser open /manage/recipe`. Run `verify-glance browser wait --role button --name "Navigate to Tags"` and `verify-glance browser click --role button --name "Navigate to Tags"`. Run `verify-glance browser wait --text "No tags yet. Tags will be created when you add recipes."` and `verify-glance browser assert --testid header-title --text Recipes`. The empty copy is visible.
- **Reject one character.** Choose `+ Add Tag`. Run `verify-glance browser click --role button --name "+ Add Tag"`, `verify-glance browser fill --selector 'input[placeholder="Enter tag name..."]' --value "x"`, and `verify-glance browser click --role button --name "Add"`. Run `verify-glance browser wait --text "No tags yet. Tags will be created when you add recipes."`. Run `verify-glance tags`. The command still prints nothing. The page shows no error message.
- **Create a tag.** The composer is still open after the rejected name. Run `verify-glance browser fill --selector 'input[placeholder="Enter tag name..."]' --value "Weeknight"` and `verify-glance browser click --role button --name "Add"`. Run `verify-glance browser wait --text "weeknight"`. The row shows `weeknight` and `(0)`.
- **Confirm the table.** Run `verify-glance tags | tee "$(verify-glance evidence)/recipe-tags/tags-after.txt"`. The command prints `weeknight`.
- **Reopen.** Run `verify-glance browser open /manage/recipe`, `verify-glance browser wait --role button --name "Navigate to Tags"`, `verify-glance browser click --role button --name "Navigate to Tags"`, and `verify-glance browser wait --text "weeknight"`. Run `verify-glance browser capture recipe-tags/list`. The capture shows `weeknight`.
- **Cancel an edit.** Drag the row left. Run `verify-glance browser swipe --text weeknight --dx -140` and `verify-glance browser click --selector ".tag-action-edit"`. Run `verify-glance browser wait --text "Edit Tag"`, `verify-glance browser fill --selector 'input[placeholder="Enter tag name..."]' --value "renamed"`, and `verify-glance browser click --role button --name "Cancel"`. Run `verify-glance browser assert --text "Edit Tag" --absent` and `verify-glance browser assert --text weeknight`. Run `verify-glance tags`. The command prints `weeknight`.
- **Delete.** Run `verify-glance browser swipe --text weeknight --dx -140` and `verify-glance browser click --selector ".tag-action-delete"`. Run `verify-glance browser wait --text "Confirm Delete"` and `verify-glance browser click --role button --name "Delete"`. Run `verify-glance browser wait --text "No tags yet. Tags will be created when you add recipes."`. Run `verify-glance tags`. The command prints nothing.

## Gotchas

- The Tags tab is not the landing tab. Recipes opens on Import. Choose `Navigate to Tags`.
- A name shorter than 2 characters is enabled in the form and rejected by the server. The page does not show the error. Prove the rejection by the list staying empty and `verify-glance tags` printing nothing.
- Stored names are lower case. Type `Weeknight` and assert `weeknight`.
- Creating a name that already exists does not add a second row and does not show an error.
- Edit and delete are touch-only. `browser swipe` sends the touch drag. A click on the row does not open them. The edit and delete buttons have no accessible name; use `.tag-action-edit` and `.tag-action-delete`.
- The Import screen sends images, text, and URLs to OpenAI. This journey does not use Import. An OpenAI failure is not a tag-list failure.
- The document title on this page is `Recipes Configuration`.
