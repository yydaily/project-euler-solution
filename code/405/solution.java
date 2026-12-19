class Solver {
    static long power(long x, long n, long mod) {
        long result = 1;
        while (n > 0) {
            if ((n & 1) != 0) result = result * x % mod;
            x = x * x % mod;
            n >>= 1;
        }
        return result;
    }

    static long solve(long k) {
        long mod = 1;
        for (int i = 0; i < 7; ++i) mod *= 17;
        long phi = mod / 17 * 16;
        long n = power(10, k, phi);
        long x = power(2, n, mod);
        long numerator = (6 * x * x - 20 * x + 14) % mod;
        return (numerator + mod) * power(15, phi - 1, mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
