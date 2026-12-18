class Solver {
    // Adjacent fractions with denominators b,d have midpoint denominator 2*b*d.
    static final long BOUND = 100_000_000 / 2;

    static long subtree(long b, long d) {
        // b < d. Count the entire chain (b, d + k*b) in one step.
        long total = (BOUND / b - d) / b + 1;
        while (d * (b + d) <= BOUND) {
            total += subtree(d, b + d);
            d += b;
        }
        return total;
    }

    public static void main(String[] args) {
        // Pairs (0/1, 1/d) give 1/(2*d), which must be strictly below 1/100.
        long total = BOUND - 50;
        for (long k = 100; k * (k + 1) <= BOUND; ++k) total += subtree(k, k + 1);
        System.out.println(total);
    }
}
