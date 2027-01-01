class Solver {
    static long valuation(long n) {
        long m = n+1, numerator = 1, sum = 0;
        for (int j = 0; j < 64; ++j) {
            long k = m+j;
            if (j > 0) {
                sum *= k >> Long.numberOfTrailingZeros(k);
                numerator *= 1-2*k;
            }
            int shift = j + Long.bitCount(k);
            if (shift < 64) sum += numerator << shift;
            // Every later summand is divisible by 2^(j+2).
            int zeros = Long.numberOfTrailingZeros(sum);
            if (sum != 0 && zeros <= j+1) return m + zeros;
        }
        throw new ArithmeticException("Increase precision");
    }

    static long solve(int limit) {
        long total = 0;
        for (long i = 1; i <= limit; ++i) total += valuation(i*i*i);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
