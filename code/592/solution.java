class Solver {
    static final long BLOCK = 1L << 17, MASK = (1L << 48) - 1;

    static long digits(long n) {
        long twos = 0, blocks = 0;
        java.util.List<Long> queries = new java.util.ArrayList<>();
        while (n > 0) {
            blocks += n/BLOCK;
            queries.add(n);
            n /= 2;
            twos += n;
        }
        queries.sort(java.util.Comparator.comparingLong(x -> x%BLOCK));

        long product = 1, linear = 0, quadratic = 0, odd = 1;
        long result = 1L << (twos%4);
        for (long x : queries) {
            long r = x%BLOCK, q = x/BLOCK;
            while (odd <= r) {
                // Low three coefficients of the product of (odd + q*BLOCK).
                quadratic = (quadratic*odd + linear*BLOCK) & MASK;
                linear = (linear*odd + product*BLOCK) & MASK;
                product = product*odd & MASK;
                odd += 2;
            }
            result = result*(product + q*(linear + q*quadratic)) & MASK;
        }
        for (; odd < BLOCK; odd += 2) product = product*odd & MASK;
        while (blocks > 0) {
            if ((blocks & 1) != 0) result = result*product & MASK;
            product = product*product & MASK;
            blocks >>= 1;
        }
        return result;
    }

    public static void main(String[] args) {
        long n = 1;
        for (int i = 2; i <= 20; ++i) n *= i;
        System.out.printf("%012X%n", digits(n));
    }
}
