class Solver {
    public static void main(String[] args) {
        // Factor out 2^10 so products modulo 5^10 fit in 64 bits.
        final long factor = 1 << 10;
        final long mod = 10_000_000_000L / factor;
        long result = 28433, base = 2;
        for (int e = 7830457 - 10; e > 0; e >>= 1) {
            if ((e & 1) != 0)
                result = result * base % mod;
            base = base * base % mod;
        }
        System.out.printf("%010d%n", factor * result + 1);
    }
}
