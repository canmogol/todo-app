import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App.tsx";

const API = "https://api.example.invalid";

function reply(body: unknown, status = 200): typeof fetch {
  return vi.fn(() => Promise.resolve(new Response(JSON.stringify(body), { status })));
}

describe("App", () => {
  it("shows the API's status after a check", async () => {
    const fetchFn = reply({ status: "ok" });
    render(<App apiUrl={API} fetchFn={fetchFn} />);
    await userEvent.click(screen.getByRole("button", { name: "Check the API" }));
    expect(await screen.findByTestId("health-status")).toHaveTextContent("ok");
    expect(fetchFn).toHaveBeenCalledWith(`${API}/health`, expect.anything());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("shows an error when the API fails", async () => {
    render(<App apiUrl={API} fetchFn={reply({ error: "down" }, 503)} />);
    await userEvent.click(screen.getByRole("button", { name: "Check the API" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("The API answered 503.");
  });

  it("shows an error when the API can't be reached", async () => {
    const fetchFn = vi.fn(() => Promise.reject(new TypeError("Failed to fetch")));
    render(<App apiUrl={API} fetchFn={fetchFn} />);
    await userEvent.click(screen.getByRole("button", { name: "Check the API" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(`Could not reach the API at ${API}.`);
  });

  it("shows a hostile status as text, never as markup", async () => {
    const hostile = '<img src=x onerror="alert(1)"><script>alert(2)</script>';
    render(<App apiUrl={API} fetchFn={reply({ status: hostile })} />);
    await userEvent.click(screen.getByRole("button", { name: "Check the API" }));
    const status = await screen.findByTestId("health-status");
    expect(status).toHaveTextContent(hostile);
    expect(status.querySelector("img, script")).toBeNull();
  });
});
