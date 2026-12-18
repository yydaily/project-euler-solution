class Solver {
    static long power(long exponent) {
        final int modulus = 100_000_000;
        long base = 1777, result = 1;
        while (exponent > 0) {
            if ((exponent & 1) != 0) result = result * base % modulus;
            base = base * base % modulus;
            exponent >>= 1;
        }
        return result;
    }

    public static void main(String[] args) {
        long value = 1;
        for (int height = 1; height <= 1855; ++height) {
            // The period of powers of 1777 modulo 10^8 divides 10^8.
            long next = power(value);
            if (next == value) break;
            value = next;
        }
        System.out.printf("%08d%n", value);
    }
}
