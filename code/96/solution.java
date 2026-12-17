import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

class Solver {
    private final int[] grid = new int[81];
    private final int[] rows = new int[9], cols = new int[9], boxes = new int[9];

    private void set(int pos, int digit) {
        int r = pos / 9, c = pos % 9;
        // Toggle the one bit that changes when placing or removing a digit.
        int bit = 1 << (digit == 0 ? grid[pos] : digit);
        rows[r] ^= bit;
        cols[c] ^= bit;
        boxes[r / 3 * 3 + c / 3] ^= bit;
        grid[pos] = digit;
    }

    private boolean solve() {
        int best = -1, choices = 0, count = 10;
        for (int pos = 0; pos < 81; pos++) {
            if (grid[pos] != 0)
                continue;
            int r = pos / 9, c = pos % 9;
            int mask = 0x3fe & ~(rows[r] | cols[c] | boxes[r / 3 * 3 + c / 3]);
            if (mask == 0)
                return false;
            int size = Integer.bitCount(mask);
            if (size < count) {
                best = pos;
                choices = mask;
                count = size;
                if (size == 1)
                    break;
            }
        }
        if (best == -1)
            return true;
        for (; choices != 0; choices &= choices - 1) {
            set(best, Integer.numberOfTrailingZeros(choices));
            if (solve())
                return true;
            set(best, 0);
        }
        return false;
    }

    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/96/in");
        int total = 0, pos = 0;
        Solver s = new Solver();
        for (String line : Files.readAllLines(input)) {
            if (line.startsWith("Grid"))
                continue;
            for (char ch : line.toCharArray()) {
                if (ch != '0')
                    s.set(pos, ch - '0');
                pos++;
            }
            if (pos == 81) {
                if (!s.solve())
                    throw new IllegalArgumentException("Unsolvable grid");
                total += 100 * s.grid[0] + 10 * s.grid[1] + s.grid[2];
                s = new Solver();
                pos = 0;
            }
        }
        System.out.println(total);
    }
}
