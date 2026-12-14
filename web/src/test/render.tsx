import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { Provider } from "react-redux";
import { makeStore } from "../app/store";

export function renderWithStore(ui: ReactElement) {
  return render(<Provider store={makeStore()}>{ui}</Provider>);
}
