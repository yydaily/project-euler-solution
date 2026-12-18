class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        int[] best = new int[limit];
        for (int n = 2; n < limit; ++n) best[n] = (n - 1) % 9 + 1;

        // The larger factor b is already optimal when its turn arrives.
        for (int b = 2; 2 * b < limit; ++b) {
            int upper = Math.min(b, (limit - 1) / b);
            for (int a = 2; a <= upper; ++a) {
                best[a * b] = Math.max(best[a * b], best[a] + best[b]);
            }
        }
        long total = 0;
        for (int score : best) total += score;
        System.out.println(total);
    }
}
