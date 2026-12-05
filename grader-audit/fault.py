"""Make an isolated arithmetic-regression control in a new output file."""
from pathlib import Path
import sys

source = Path(__file__).with_name("solution.go").read_text()
before = "return normalized[i][0] < normalized[j][0]"
after = "return normalized[i][0] - normalized[j][0] < 0"
assert source.count(before) == 1
with Path(sys.argv[1]).open("x") as output:
    output.write(source.replace(before, after))
