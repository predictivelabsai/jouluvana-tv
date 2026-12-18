(function () {
  if (typeof mermaid === "undefined") return;
  mermaid.initialize({
    startOnLoad: true,
    theme: "base",
    securityLevel: "strict",
    flowchart: { useMaxWidth: true, htmlLabels: true, curve: "basis" },
    themeVariables: {
      primaryColor: "#f6efe2",
      primaryTextColor: "#1c2230",
      primaryBorderColor: "#1b2a8a",
      lineColor: "#46516b",
      secondaryColor: "#e8f2ee",
      tertiaryColor: "#fffaf0",
      fontFamily: "Nunito, system-ui, sans-serif"
    }
  });
})();
