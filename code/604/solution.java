class Solver {
    static long solve(long n) {
        final int limit = 2200000;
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
                // An unpaired step can use a balanced vector of odd sum.
                if (extra%2 == 1 && s%2 == 0 && budget%s < 2)
                    throw new ArithmeticException("balance not certified");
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
