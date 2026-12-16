class Solver {
    private static final long SPLIT = 100_000L;
    private static final long MOD = SPLIT * SPLIT;

    private static long multiplyMod(long a, long b) {
        // The product of the two high parts is a multiple of 10^10.
        // Each remaining product has a factor below 10^5, so it fits in 64 bits.
        long low = a % SPLIT;
        return (low * b + (a - low) * (b % SPLIT)) % MOD;
    }

    private static long selfPower(int n) {
        long result = 1, base = n;
        for (int exponent = n; exponent > 0; exponent >>= 1) {
            if ((exponent & 1) != 0) {
                result = multiplyMod(result, base);
            }
            base = multiplyMod(base, base);
        }
        return result;
    }

    static long lastTenDigits(int limit) {
        long sum = 0;
        for (int n = 1; n <= limit; n++) {
            // Multiples of 10 contribute at least ten trailing zeros.
            if (n % 10 != 0) {
                sum += selfPower(n);
            }
        }
        return sum % MOD;
    }

    public static void main(String[] args) {
        System.out.printf("%010d%n", lastTenDigits(1000));
    }
}
