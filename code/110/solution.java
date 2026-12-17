class Solver {
    private static final long LIMIT = 4000000;
    // 3^15 exceeds twice the required number of solutions.
    private static final int[] FACTORS = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};
    private static long best = 1;

    private static void search(int index, int maxExp, long n, long divisors) {
        if (divisors > 2 * LIMIT) {
            best = n;
            return;
        }
        if (index == FACTORS.length)
            return;
        int p = FACTORS[index];
        // Each additional prime factor costs at least p and at most triples the count.
        long budget = (best - 1) / n;
        for (long possible = divisors; possible <= 2 * LIMIT; possible *= 3) {
            budget /= p;
            if (budget == 0)
                return;
        }

        for (int e = 1; e <= maxExp; e++) {
            if (n > (best - 1) / p)
                break;
            n *= p;
            search(index + 1, e, n, divisors * (2 * e + 1));
        }
    }

    public static void main(String[] args) {
        for (int p : FACTORS)
            best *= p;
        search(0, Long.SIZE - 1, 1, 1);
        System.out.println(best);
    }
}
