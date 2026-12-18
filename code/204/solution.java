class Solver {
    static final int[] PRIMES = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
                                 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97};

    static int count(int i, int limit) {
        if (limit <= PRIMES[i]) return limit;
        if (i == 0) return Integer.SIZE - Integer.numberOfLeadingZeros(limit);
        // Split according to divisibility by the largest allowed prime.
        return count(i - 1, limit) + count(i, limit / PRIMES[i]);
    }

    public static void main(String[] args) {
        System.out.println(count(PRIMES.length - 1, 1_000_000_000));
    }
}
