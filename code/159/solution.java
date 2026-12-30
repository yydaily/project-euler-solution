class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        int[] best = new int[limit];
        for (int n = 2; n < limit; ++n) best[n] = (n - 1) % 9 + 1;

        for (int a = 2; a * a < limit; ++a) {
            int score = best[a];
            if (score > (a - 1) % 9 + 1) continue;  // A better split rules out a as a single factor.
            for (int b = a; a * b < limit; ++b) {
                best[a * b] = Math.max(best[a * b], score + best[b]);
            }
        }
        long total = 0;
        for (int score : best) total += score;
        System.out.println(total);
    }
}
