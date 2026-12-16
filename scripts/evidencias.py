"""Archiva los reportes de la entrega desde GitHub Actions sin reconstruir imágenes."""
import json
import subprocess
import tempfile
from pathlib import Path

from reportlab.lib.pagesizes import A4
from reportlab.pdfgen import canvas

REPO = "agusbenoit/hackademy-docker-kubernetes-security"
RUN = "49692887171"
SHA = "619c5a5632e44bb6f07283590f20d29f1feed8b9"
ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "docs" / "evidencias" / RUN
URL = f"https://github.com/{REPO}/actions/runs/{RUN}"


def collect(folder):
    rows = []
    for service in ("frontend", "api", "postgres"):
        name = "hackademy-" + service
        files = []
        for prefix, suffix in (("trivy", ".json"), ("sbom", ".cdx.json")):
            path = folder / (name + suffix)
            if not path.exists():
                subprocess.run(["gh", "run", "download", RUN, "--repo", REPO,
                                "--name", prefix + "-" + name, "--dir", str(folder)],
                               check=True)
            files.append(path)
        report, sbom = [json.loads(p.read_bytes()) for p in files]
        if sbom.get("bomFormat") != "CycloneDX" or not sbom.get("components"):
            raise ValueError(f"Inventario vacío o inválido en {name}")
        tags = report["Metadata"].get("RepoTags") or []
        if not any(tag.split("/")[-1] == name + ":" + SHA for tag in tags):
            raise ValueError(f"Tag inesperado en {name}: {tags}")
        results = report["Results"]
        if not results or not any(r.get("Class") == "os-pkgs" for r in results):
            raise ValueError(f"Falta el análisis del sistema operativo en {name}")
        severity = [v["Severity"] for r in results for v in r.get("Vulnerabilities") or []]
        rows.append((name, severity.count("HIGH"), severity.count("CRITICAL"),
                     len(sbom["components"]), report.get("CreatedAt", "")[:19]))
    return rows


def render(path, rows):
    pdf = canvas.Canvas(str(path), pagesize=A4)
    pdf.setTitle("Hackademy | Escaneo de imágenes")
    pdf.setFillColorRGB(.05, .14, .23)
    pdf.rect(0, 665, 596, 178, fill=1, stroke=0)
    pdf.setFillColorRGB(.3, .9, .8)
    pdf.setFont("Helvetica-Bold", 12)
    pdf.drawString(41, 791, "HACKADEMY    /    DOCKER & KUBERNETES SECURITY")
    pdf.setFillColorRGB(1, 1, 1)
    pdf.setFont("Helvetica-Bold", 26)
    pdf.drawString(41, 735, "Escaneo de imágenes")
    pdf.setFont("Helvetica", 11)
    pdf.drawString(41, 698, "GitHub Actions    /    Ejecución 10    /    main    /    Trivy 0.77.0")
    pdf.setFillColorRGB(.05, .14, .23)
    pdf.setFont("Helvetica-Bold", 14)
    pdf.drawString(41, 620, "Resultados del análisis por imagen")
    for i, row in enumerate([("Componente", "HIGH", "CRITICAL", "SBOM*", "Fecha del JSON"), *rows]):
        y = 576 - i * 42
        pdf.setFont("Helvetica-Bold" if not i else "Helvetica", 10)
        for x, val in zip((41, 196, 265, 350, 429), row):
            pdf.drawString(x, y, str(val))
        pdf.setStrokeColorRGB(.8, .85, .88)
        pdf.line(41, y - 12, 552, y - 12)
    pdf.drawString(41, 398, "* Cantidad de componentes en el inventario CycloneDX de la misma ejecución.")
    pdf.setFont("Helvetica-Bold", 14)
    pdf.drawString(41, 343, "Criterio de aceptación")
    pdf.setFont("Helvetica", 11)
    for i, line in enumerate([
        "Trivy analiza el archivo exportado de cada imagen. Un hallazgo HIGH o CRITICAL",
        "hace fallar el control. El informe excluye las demás severidades.",
        "Los resultados corresponden a la base de vulnerabilidades del momento del análisis.",
        "", "Commit " + SHA, "Fuente " + URL,
        "", "Los tres JSON originales y sus SBOM acompañan este resumen."]):
        pdf.drawString(41, 310 - i * 21, line)
    pdf.linkURL(URL, (41, 200, 554, 218))
    pdf.save()


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=OUT) as tmp:
        folder = Path(tmp)
        rows = collect(folder)
        render(folder / "trivy.pdf", rows)
        for path in folder.iterdir():
            if path.suffix in (".json", ".pdf"):
                path.replace(OUT / path.name)
    print(OUT, *rows, sep="\n")
    if any(h or c for _, h, c, *_ in rows):
        raise SystemExit("Hay hallazgos HIGH o CRITICAL. Revisar los JSON.")
