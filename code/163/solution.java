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
        int[][] cuts = new int[lines.size()][lines.size()];
        for (int i = 0; i < lines.size(); ++i) {
            Line l = lines.get(i);
            for (int j = 0; j < i; ++j) {
                Line r = lines.get(j);
                int det = l.a * r.b - l.b * r.a;
                if (det == 0) continue;
                // All nonzero determinants divide 6.
                int x = 6 * (l.c * r.b - l.b * r.c) / det;
                int y = 6 * (l.a * r.c - l.c * r.a) / det;
                if (x < 0 || y < 0 || x + y > 6 * n) continue;
                cuts[i][j] = 1 + x * (6 * n + 1) + y;
                for (int k = 0; k < j; ++k) {
                    if (cuts[i][k] != 0 && cuts[j][k] != 0 && cuts[i][k] != cuts[i][j]) ++total;
                }
            }
        }
        System.out.println(total);
    }
}
