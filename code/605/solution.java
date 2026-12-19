class Solver {
    static long power2(int exp, long mod) {
        long value = 1, base = 2;
        while (exp > 0) {
            if ((exp & 1) != 0) value = value*base%mod;
            base = base*base%mod;
            exp >>= 1;
        }
        return value;
    }

    static long solve() {
        final int n = 100000007, k = 10007;
        final long mod = 100000000;
        // D = 2^n-1 is 1 modulo n, so no reduction is needed.
        if (power2(n, n) != 2) throw new ArithmeticException("reduction needed");
        long d = (power2(n, mod)-1+mod)%mod;
        long num = power2(n-k, mod)*(((k-1)*d+n)%mod)%mod;
        return num*d%mod*d%mod;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%08d%n", solve());
    }
}
