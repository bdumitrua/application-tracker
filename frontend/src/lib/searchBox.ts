/** A search box over a value kept in the page URL */
export type SearchBox = {
  /** what the user sees and types */
  text: string;
  /** the value the box has already taken into account */
  url: string;
  /** texts sent to the URL that have not come back yet, oldest first */
  sent: string[];
};

export function openSearchBox(url: string): SearchBox {
  return { text: url, url, sent: [] };
}

export function typeText(box: SearchBox, text: string): SearchBox {
  return { ...box, text };
}

/** The URL keeps no spaces around the text */
export function sendText(box: SearchBox, text: string): SearchBox {
  return { ...box, sent: [...box.sent, text.trim()] };
}

/**
 * The URL has a new value. The router applies it later than it was sent, so the
 * box's own text coming back changes nothing: more may have been typed since.
 * Any other value came from outside (reset, back button) and is shown.
 */
export function followUrl(box: SearchBox, url: string): SearchBox {
  const index = box.sent.indexOf(url.trim());
  if (index === -1) return openSearchBox(url);
  return { ...box, url, sent: box.sent.slice(index + 1) };
}
