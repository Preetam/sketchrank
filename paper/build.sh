#!/bin/sh
set -eu
cd "$(dirname "$0")"
for f in ablation-summary.csv comparison.csv selected.csv timings.csv.gz; do cp "../benchmarks/archive/$f" "$f"; done
python3 generate.py
python3 plots.py
compile() { pdflatex -interaction=nonstopmode -halt-on-error sketchrank.tex; }
compile
bibtex sketchrank
compile
compile
cp sketchrank.pdf ../paper.pdf
