class Solver {
    static final int[] PRIMES = {
        2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
        43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97
    };

    static long count(int start, int k, long quotient) {
        // Inclusion-exclusion weight (-1)^k * C(k-1, 3).
        int weight = k < 4 ? 0 : (k - 1) * (k - 2) * (k - 3) / 6;
        long total = (k % 2 == 0 ? weight : -weight) * quotient;
        for (int i = start; i < PRIMES.length && PRIMES[i] <= quotient; ++i) {
            total += count(i + 1, k + 1, quotient / PRIMES[i]);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(0, 0, 10000000000000000L - 1));
    }
}
