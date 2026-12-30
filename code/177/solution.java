import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final double tolerance = 1e-13;
        double[] logs = new double[180];
        for (int i = 1; i < 180; ++i) {
            logs[i] = Math.log(Math.sin(Math.toRadians(Math.min(i, 180 - i))));
        }
        int total = 0;
        for (int t = 2; t <= 90; ++t) {
            int u = 180 - t;
            double[] values = new double[(u - 1) * (t - 1)];
            int size = 0;
            for (int a = 1; a < u; ++a) {
                for (int b = 1; b < t; ++b) {
                    values[size++] = (logs[a] - logs[u - a]) + (logs[b] - logs[t - b]);
                }
            }
            Arrays.sort(values);

            // Count fixed labelings under the identity and half-turn.
            int fixed = 0, start = 0;
            for (int i = 0; i < size; ++i) {
                while (values[i] - values[start] > tolerance) ++start;
                fixed += 1 + 2 * (i - start);
                if (Math.abs(2 * values[i]) <= tolerance) ++fixed;
            }

            // Reflections and the extra symmetries at a right angle.
            if (t % 2 == 0) fixed += (u - 1) + (t - 1);
            if (t == 90) {
                fixed += 2 + 2 * size;
                total += fixed / 8;
            } else {
                total += fixed / 4;
            }
        }
        System.out.println(total);
    }
}
