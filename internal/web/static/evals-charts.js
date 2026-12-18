(function () {
  var el = document.getElementById("eval-data");
  if (!el || typeof Plotly === "undefined") return;
  var data;
  try {
    data = JSON.parse(el.getAttribute("data-eval") || "{}");
  } catch (e) {
    return;
  }

  var langs = (data.languages || []).slice().reverse();
  var yLabels = langs.map(function (r) { return "#" + r.rank + " " + r.name + " (" + r.code + ")"; });
  var overallVals = langs.map(function (r) { return r.overall; });
  var grammarVals = langs.map(function (r) { return r.grammar; });
  var overallColors = langs.map(function (r) {
    if (r.code === "et") return "#c92a2a";
    if (r.overall >= 90) return "#1b4d3e";
    if (r.overall >= 85) return "#2f6b57";
    return "#b06d1a";
  });

  var chart1 = document.getElementById("chart-lang-accuracy");
  if (chart1) {
    Plotly.newPlot(
      chart1,
      [
        {
          type: "bar",
          orientation: "h",
          name: "Overall Accuracy (%)",
          y: yLabels,
          x: overallVals,
          text: overallVals.map(function (v) { return v.toFixed(1) + "%"; }),
          textposition: "outside",
          marker: { color: overallColors },
          hovertemplate: "%{y}<br>Overall: %{x:.1f}%<extra></extra>"
        },
        {
          type: "bar",
          orientation: "h",
          name: "Grammar Accuracy (%)",
          y: yLabels,
          x: grammarVals,
          marker: { color: "rgba(27, 42, 138, 0.35)" },
          hovertemplate: "%{y}<br>Grammar: %{x:.1f}%<extra></extra>"
        }
      ],
      {
        barmode: "group",
        margin: { l: 150, r: 52, t: 24, b: 44 },
        xaxis: { title: "Score (%)", range: [0, 108], gridcolor: "#e6e0d4" },
        yaxis: { automargin: true },
        legend: { orientation: "h", y: -0.14, x: 0 },
        paper_bgcolor: "rgba(0,0,0,0)",
        plot_bgcolor: "rgba(0,0,0,0)",
        font: { family: "Nunito, system-ui, sans-serif", size: 12, color: "#1c2230" },
        height: 490
      },
      { responsive: true, displayModeBar: false }
    );
  }

  var models = data.estonian_models || [];
  var chart2 = document.getElementById("chart-et-models");
  if (chart2 && models.length) {
    var mNames = models.map(function (m) { return m.model; });
    Plotly.newPlot(
      chart2,
      [
        {
          type: "bar",
          name: "Overall Accuracy (%)",
          x: mNames,
          y: models.map(function (m) { return m.overall; }),
          text: models.map(function (m) { return m.overall.toFixed(1) + "%"; }),
          textposition: "outside",
          marker: { color: ["#c92a2a", "#9c5710", "#1b4d3e"] },
          yaxis: "y",
          hovertemplate: "%{x}<br>Overall: %{y:.1f}%<extra></extra>"
        },
        {
          type: "bar",
          name: "Grammar (%)",
          x: mNames,
          y: models.map(function (m) { return m.grammar; }),
          text: models.map(function (m) { return m.grammar.toFixed(1) + "%"; }),
          textposition: "outside",
          marker: { color: "rgba(27, 42, 138, 0.45)" },
          yaxis: "y",
          hovertemplate: "%{x}<br>Grammar: %{y:.1f}%<extra></extra>"
        },
        {
          type: "scatter",
          mode: "lines+markers+text",
          name: "Median Latency (ms)",
          x: mNames,
          y: models.map(function (m) { return m.median_ms; }),
          text: models.map(function (m) { return m.median_ms + " ms"; }),
          textposition: "top center",
          line: { color: "#1b2a8a", width: 2.5 },
          marker: { size: 9, color: "#1b2a8a" },
          yaxis: "y2",
          hovertemplate: "%{x}<br>Median Latency: %{y} ms<extra></extra>"
        }
      ],
      {
        barmode: "group",
        margin: { l: 52, r: 64, t: 28, b: 64 },
        yaxis: { title: "Accuracy (%)", range: [0, 108], gridcolor: "#e6e0d4" },
        yaxis2: {
          title: "Median Latency (ms)",
          overlaying: "y",
          side: "right",
          range: [0, 2300],
          showgrid: false
        },
        legend: { orientation: "h", y: -0.22, x: 0 },
        paper_bgcolor: "rgba(0,0,0,0)",
        plot_bgcolor: "rgba(0,0,0,0)",
        font: { family: "Nunito, system-ui, sans-serif", size: 12, color: "#1c2230" },
        height: 360
      },
      { responsive: true, displayModeBar: false }
    );
  }
})();
