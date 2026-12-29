class Solver {
    private static final int LIMIT = 12_000;

    private static void extend(int[] best, int product, int k, int start) {
        int last = 1 + (LIMIT - k) / (product - 1);
        for (int factor = start; factor <= last; factor++) {
            // k = product - sum + number of non-unit factors.
            int nextK = k + (product - 1) * (factor - 1);
            int value = product * factor;
            best[nextK] = Math.min(best[nextK], value);
            // Any further factor must be at least this one.
            if (nextK + (value - 1) * (factor - 1) <= LIMIT)
                extend(best, value, nextK, factor);
        }
    }

    public static void main(String[] args) {
        int[] best = new int[LIMIT + 1];
        // [2, k] plus k - 2 ones gives a valid product of 2k.
        for (int k = 2; k <= LIMIT; k++)
            best[k] = 2 * k;
        for (int first = 2; 1 + (first - 1) * (first - 1) <= LIMIT; first++)
            extend(best, first, 1, first);

        boolean[] seen = new boolean[2 * LIMIT + 1];
        int total = 0;
        for (int k = 2; k <= LIMIT; k++) {
            if (!seen[best[k]]) {
                seen[best[k]] = true;
                total += best[k];
            }
        }
        System.out.println(total);
    }
}
