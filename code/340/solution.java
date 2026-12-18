class Solver {
    static final long MOD = 1000000000;

    static long power(int base, int exponent) {
        long value = 1;
        for (int i = 0; i < exponent; ++i) value *= base;
        return value;
    }

    static long triangle(long n) {
        // Divide before reducing modulo the even modulus.
        if (n % 2 == 0) return (n / 2 % MOD) * ((n + 1) % MOD) % MOD;
        return (n % MOD) * ((n + 1) / 2 % MOD) % MOD;
    }

    static long solve(long a, long b, long c) {
        long q = b / a, r = b % a;
        long floors = ((a % MOD) * triangle(q - 1) + (q % MOD) * ((r + 1) % MOD)) % MOD;
        long constant = 4 * (a - c) % MOD;
        long step = (4 * a - 3 * c) % MOD;
        return (triangle(b) + constant * ((b + 1) % MOD) + step * floors) % MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(power(21, 7), power(7, 21), power(12, 7)));
    }
}
