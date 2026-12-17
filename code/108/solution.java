class Solver {
    private static final long LIMIT = 1000;
    // 3^7 exceeds twice the required number of solutions.
    private static final int[] FACTORS = {2, 3, 5, 7, 11, 13, 17};
    private static long best = 1;

    private static void search(int index, int maxExp, long n, long divisors) {
        if (divisors > 2 * LIMIT) {
            best = n;
            return;
        }
        if (index == FACTORS.length)
            return;
        int p = FACTORS[index];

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
