<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <title>Reports - Admin</title>

  <style>
    body {
      font-family: sans-serif;
      padding: 24px;
    }

    h1, h2 {
      margin-top: 0;
    }

    table {
      border-collapse: collapse;
      width: 100%;
      margin-top: 16px;
    }

    th, td {
      border: 1px solid #ccc;
      padding: 8px;
      text-align: left;
      vertical-align: top;
    }

    th {
      background: #f4f4f4;
    }

    .muted {
      color: #666;
      font-size: 14px;
    }

    .risk {
      white-space: nowrap;
      font-weight: bold;
    }

    .findings {
      max-width: 900px;
      word-break: break-word;
    }

    ul {
      margin: 0;
      padding-left: 18px;
    }

    a {
      color: #0366d6;
      text-decoration: none;
    }
  </style>
</head>

<body>

<h1>Reports</h1>
<p class="muted">
  This page shows aggregated events (visit/submit). No credentials are stored.
</p>

<!-- ===================== -->
<!-- Aggregated Statistics -->
<!-- ===================== -->

<table>
  <tr>
    <th>Scenario ID</th>
    <th>Visits</th>
    <th>Submits</th>
    <th>Submit Rate</th>
  </tr>

  {{range .Rows}}
  <tr>
    <td>{{.ScenarioID}}</td>
    <td>{{.Visits}}</td>
    <td>{{.Submits}}</td>
    <td>{{printf "%.1f" .RatePct}}%</td>
  </tr>
  {{else}}
  <tr>
    <td colspan="4">No data.</td>
  </tr>
  {{end}}
</table>

<!-- ========== -->
<!-- Detections -->
<!-- ========== -->

<h2 style="margin-top:32px;">Detections</h2>
<p class="muted">
  Explainable rule-based findings and risk scores.
</p>

<table>
  <tr>
    <th>Scenario ID</th>
    <th>Risk</th>
    <th>Findings</th>
  </tr>

  {{if .Alerts}}
    {{range .Alerts}}
    <tr>
      <td>{{.ScenarioID}}</td>
      <td class="risk">{{.RiskScore}}/100</td>
      <td class="findings">
        <ul>
          {{range .Findings}}
            <li>
              <b>{{.RuleID}}</b> ({{.Weight}}):
              {{.Message}}
            </li>
          {{end}}
        </ul>
      </td>
    </tr>
    {{end}}
  {{else}}
    <tr>
      <td colspan="3">No detections yet.</td>
    </tr>
  {{end}}
</table>

<p style="margin-top: 24px;">
  <a href="/admin">← Back to Admin Home</a>
</p>

</body>
</html>
