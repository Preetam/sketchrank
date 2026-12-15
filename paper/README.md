# SketchRank manuscript

Open sketchrank.tex as the main document in Overleaf and choose pdfLaTeX. The generated table and TikZ figure are included. No external plots, shell escape or Python installation are needed on Overleaf.

To regenerate everything locally, run bash paper/build.sh from the repository root to update paper.pdf with Python 3 with Matplotlib, pdfLaTeX, BibTeX, Latin Modern, TikZ and the TeX packages listed in sketchrank.tex. The scripts read timings.csv.gz and the summary CSVs copied from ../benchmarks/archive in the research repository. The full repository contains the experimental logs and Lean project.

Draft for author review. The paper has not been peer reviewed.
