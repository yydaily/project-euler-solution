class Solver {
    public static void main(String[] args) {
        long best = 0, choose = 1;
        for (int n = 1; n <= 26; ++n) {
            choose = choose * (27 - n) / n;
            // Split into two decreasing runs, excluding all n+1 decreasing cuts.
            long ways = (1L << n) - n - 1;
            best = Math.max(best, choose * ways);
        }
        System.out.println(best);
    }
}
