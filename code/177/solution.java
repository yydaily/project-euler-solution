import java.util.Arrays;
import java.util.Comparator;

class Solver {
    static class Pair {
        final double value;
        final int a, b;

        Pair(double value, int a, int b) {
            this.value = value;
            this.a = a;
            this.b = b;
        }
    }

    static boolean canonical(int t, int a, int b, int c, int d) {
        int u = 180 - t;
        int[] angles = {a, b, c, d};
        int[] mirror = {u - a, t - d, u - c, t - b};
        // An odd rotation preserves the chosen intersection angle only at 90 degrees.
        for (int shift = 0; shift < 4; shift += (t == 90 ? 1 : 2)) {
            for (int[] order : new int[][]{angles, mirror}) {
                for (int i = 0; i < 4; ++i) {
                    int other = order[(i + shift) % 4];
                    if (other < angles[i]) return false;
                    if (other > angles[i]) break;
                }
            }
        }
        return true;
    }

    public static void main(String[] args) {
        final double tolerance = 1e-13;
        double[] logs = new double[180];
        for (int i = 1; i < 180; ++i) {
            logs[i] = Math.log(Math.sin(Math.toRadians(Math.min(i, 180 - i))));
        }
        int total = 0;
        for (int t = 2; t <= 90; ++t) {
            int u = 180 - t;
            Pair[] pairs = new Pair[(u - 1) * (t - 1)];
            int size = 0;
            for (int a = 1; a < u; ++a) {
                for (int b = 1; b < t; ++b) {
                    double value = (logs[a] - logs[u - a]) + (logs[b] - logs[t - b]);
                    pairs[size++] = new Pair(value, a, b);
                }
            }
            Arrays.sort(pairs, Comparator.comparingDouble(p -> p.value));

            // Both paths from A to C must give the same log(OC/OA).
            int start = 0;
            for (Pair p : pairs) {
                while (p.value - pairs[start].value > tolerance) ++start;
                for (int j = start; j < size && pairs[j].value - p.value <= tolerance; ++j) {
                    if (canonical(t, p.a, p.b, u - pairs[j].a, t - pairs[j].b)) ++total;
                }
            }
        }
        System.out.println(total);
    }
}
