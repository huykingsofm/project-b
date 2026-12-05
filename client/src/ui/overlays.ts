// Overlay is a panel that stands over the game in the middle of the screen: the panels of the
// equipment and of the inventory, or the settings.
export interface Overlay {
  readonly isOpen: boolean;
  open(): void;
  close(): void;
}

// Overlays keep at most one overlay open: opening one closes the one that was open, so none is
// drawn over another.
export class Overlays {
  constructor(private readonly all: readonly Overlay[]) {}

  // toggle closes the overlay when it is open, and otherwise opens it in place of the one that is.
  toggle(overlay: Overlay): void {
    if (overlay.isOpen) {
      overlay.close();
      return;
    }
    this.closeOpen();
    overlay.open();
  }

  // closeOpen closes the overlay that is open, and says whether there was one.
  closeOpen(): boolean {
    const open = this.all.filter((overlay) => overlay.isOpen);
    for (const overlay of open) overlay.close();
    return open.length > 0;
  }
}
