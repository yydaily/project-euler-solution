class Solver {
    static double sumShapes(int[] rows, int depth, int left, int largest) {
        if (left > 0) {
            double sum = 0;
            for (int k = Math.min(left, largest); k > 0; --k) {
                rows[depth] = k;
                sum += sumShapes(rows, depth + 1, left - k, k);
            }
            return sum;
        }
        if (depth == 1) return 0;  // Stationary eigenvalue.
        int hooks = 1, first = 0, second = 0;
        for (int i = 0; i < depth; ++i) {
            for (int j = 0; j < rows[i]; ++j) {
                int hook = rows[i] - j;
                for (int k = i + 1; k < depth; ++k) if (rows[k] > j) ++hook;
                hooks *= hook;
                first += j - i;
                second += (j - i) * (j - i);
            }
        }
        int n = rows.length, fact = 1;
        for (int i = 2; i <= n; ++i) fact *= i;
        int dim = fact / hooks, triples = n * (n - 1) * (n - 2) / 6;
        // gap = 6 * triples * (1 - eigenvalue), with multiplicity dim^2.
        int gap = 5 * triples - (n - 2) * first - second + n * (n - 1) / 2;
        return 6.0 * triples * dim * dim / gap;
    }

    public static void main(String[] args) {
        System.out.println(Math.round(sumShapes(new int[11], 0, 11, 11)));
    }
}
