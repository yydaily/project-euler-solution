class Solver {
    static long power(long a, long n, long mod) {
        long result = 1;
        while (n > 0) {
            if (n % 2 == 1) result = result * a % mod;
            a = a * a % mod;
            n /= 2;
        }
        return result;
    }

    static long phi(long n) {
        long result = n;
        for (int p : new int[]{2, 3, 13}) {
            if (n % p == 0) result -= result / p;
        }
        return result;
    }

    static long cycles(int depth, long mod) {
        if (depth == 0) return 10000 % mod;
        long period = phi(mod);
        long inner = phi(2 * period);
        // Lift reduced exponents past the non-coprime prime-power thresholds.
        long h = (cycles(depth - 1, inner) + inner - 2) % inner + inner;
        // Keep the extra factor of two for the division in the second exponent.
        long e = power(3, h, 2 * period) + 4 * period;
        return power(2, e, mod) * power(3, (e - 3) / 2, mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(cycles(3, 28561L * 28561));
    }
}
