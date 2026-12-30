import java.util.ArrayList;
import java.util.List;

class Solver {
    record Line(int a, int b, int c) {}  // ax + by = c

    public static void main(String[] args) {
        final int n = 36;
        List<Line> lines = new ArrayList<>();
        for (int k = 0; k <= n; ++k) {
            lines.add(new Line(1, 0, k));
            lines.add(new Line(0, 1, k));
            lines.add(new Line(1, 1, k));
        }
        for (int k = 1 - n; k < n; ++k) {
            lines.add(new Line(1, -1, k));
            lines.add(new Line(2, 1, n + k));
            lines.add(new Line(1, 2, n + k));
        }

        int total = 0;
        // Bit j records an intersection with earlier line j.
        long[][] cuts = new long[lines.size()][(lines.size() + 63) / 64];
        for (int i = 0; i < lines.size(); ++i) {
            Line l = lines.get(i);
            int[] seen = new int[6 * n + 1];
            for (int j = 0; j < i; ++j) {
                Line r = lines.get(j);
                int det = l.a * r.b - l.b * r.a;
                if (det == 0) continue;
                // All nonzero determinants divide 6.
                int x = 6 * (l.c * r.b - l.b * r.c) / det;
                int y = 6 * (l.a * r.c - l.c * r.a) / det;
                if (x < 0 || y < 0 || x + y > 6 * n) continue;
                // On this line x determines y unless the line is vertical.
                int t = l.b != 0 ? x : y;
                for (int k = 0; k <= j / 64; ++k) {
                    total += Long.bitCount(cuts[i][k] & cuts[j][k]);
                }
                total -= seen[t];
                ++seen[t];
                cuts[i][j / 64] |= 1L << (j % 64);
            }
        }
        System.out.println(total);
    }
}
