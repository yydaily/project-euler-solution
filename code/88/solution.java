class Solver {
    private static final int LIMIT = 12_000;

    private static void extend(int[] best, int product, int k, int start) {
        for (int factor = start; product * factor <= 2 * LIMIT; factor++) {
            // k = product - sum + number of non-unit factors.
            int nextK = k + (product - 1) * (factor - 1);
            if (nextK > LIMIT)
                break;
            int value = product * factor;
            best[nextK] = Math.min(best[nextK], value);
            extend(best, value, nextK, factor);
        }
    }

    public static void main(String[] args) {
        int[] best = new int[LIMIT + 1];
        // [2, k] plus k - 2 ones gives a valid product of 2k.
        for (int k = 2; k <= LIMIT; k++)
            best[k] = 2 * k;
        for (int first = 2; first * first <= 2 * LIMIT; first++)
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
