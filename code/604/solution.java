class Solver {
    static long solve(long n) {
        final int limit = (int)Math.min(2200000, 2*n+2);
        int[] phi = new int[limit+1];
        for (int i = 1; i <= limit; ++i) phi[i] = i;
        for (int p = 2; p <= limit; ++p)
            if (phi[p] == p)
                for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;

        long budget = 2*n, points = 1;
        for (int s = 2; s <= limit; ++s) {
            long cost = (long)s*phi[s];
            if (cost > budget) {
                long extra = budget/s;
                // An odd number of steps with no slack needs an exact balance.
                // At sums 18 and 30 no three distinct paired offsets sum to zero.
                if (extra%2 == 1 && s%2 == 0 && budget%s == 0) {
                    if (s%4 == 0 || extra == 1 || extra == phi[s]-1 || s == 18 || s == 30)
                        --extra;
                }
                return points + extra;
            }
            points += phi[s];
            budget -= cost;
        }
        throw new ArithmeticException("increase sieve limit");
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
