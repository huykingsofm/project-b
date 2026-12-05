// element makes an element of the tag with the class, or with none for an empty class.
export function element<K extends keyof HTMLElementTagNameMap>(
  tag: K, className: string,
): HTMLElementTagNameMap[K] {
  const made = document.createElement(tag);
  if (className !== '') made.className = className;
  return made;
}

// toggleData sets a data attribute with no value on the element, or takes it off.
export function toggleData(target: HTMLElement, name: string, on: boolean): void {
  if (on) target.dataset[name] = '';
  else delete target.dataset[name];
}
