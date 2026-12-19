class Solver {
    static int[] order = {3, 4, 2, 5, 1, 6, 0};
    static int[] factorial = {1, 1, 2, 6, 24, 120, 720, 5040};
    static int[][] choose = new int[8][8];
    static int[] z = new int[8];
    static int[] weight = new int[8];

    static long score() {
        long value = 0;
        for (int i = 0; i <= 7; i++) {
            if (weight[i] == 0) {
                // At a root i+1, the sign of the derivative decides the interval.
                int derivative = 0;
                for (int j = 0; j <= 7; j++)
                    if (j != i) derivative += weight[j] * (420 / (i - j));
                if (derivative >= 0) return 0;
            }
            value += (long) weight[i] * (362880 / (i + 2));
        }
        return value / 5040 - 1;
    }

    static long extend(int depth, int remaining) {
        if (depth == 7) {
            weight[7] = remaining;
            return score();
        }
        int i = order[depth], step = factorial[depth];
        int direction = i < order[0] ? 1 : -1;
        int residue = 0;
        for (int j = 1; j <= depth; j++)
            residue -= choose[depth][j] * z[i + direction * j];
        int first = (residue % step + step) % step;
        long total = 0;
        for (int v = first; choose[7][i] * v < remaining; v += step) {
            z[i] = v;
            weight[i] = choose[7][i] * v;
            total += extend(depth + 1, remaining - weight[i]);
        }
        return total;
    }

    public static void main(String[] args) {
        for (int i = 0; i <= 7; i++) {
            choose[i][0] = choose[i][i] = 1;
            for (int j = 1; j < i; j++) choose[i][j] = choose[i - 1][j - 1] + choose[i - 1][j];
        }
        System.out.println(extend(0, 5040));
    }
}
