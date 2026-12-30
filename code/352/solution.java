class Solver {
    static double expected(int size, double p) {
        double q = 1 - p;
        // Larger first groups cannot improve on splitting into smaller groups.
        int bound = 1;
        while (bound < size && (bound + 1 + p / q) * Math.pow(q, bound + 1) > 1) ++bound;

        double[] clear = new double[bound + 1], weighted = new double[bound + 1];
        double[] cost = new double[size + 1];
        for (int i = 0; i <= bound; ++i) clear[i] = Math.pow(q, i);
        int[] choices = new int[bound];
        choices[0] = 1;
        int count = 1;
        for (int n = 1; n <= size; ++n) {
            if (n > 1 && n <= bound) {
                double best = n;
                for (int k = 1; k < n; ++k) {
                    double next = weighted[k] + (1 - clear[k]) * cost[n - k]
                                + clear[k] * weighted[n - k];
                    best = Math.min(best, next);
                }
                weighted[n] = 1 - clear[n] + best;
            }
            cost[n] = n;
            for (int i = 0; i < count; ++i) {
                int k = choices[i];
                cost[n] = Math.min(cost[n], 1 + weighted[k] + cost[n - k]);
            }
            // Keep a whole group only if it beats every split into smaller groups.
            if (n > 1 && n <= bound && 1 + weighted[n] < cost[n]) {
                cost[n] = 1 + weighted[n];
                choices[count++] = n;
            }
        }
        return cost[size];
    }

    static double solve() {
        double total = 0;
        for (int i = 1; i <= 50; ++i) total += expected(10000, i / 100.0);
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve());
    }
}
