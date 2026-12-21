class Solver {
    static final long mod = 1234567891;

    static long inverse(long a) {
        long b = mod, x = 1, y = 0;
        while (b != 0) {
            long q = a / b, r = a % b, z = x - q*y;
            a = b;
            b = r;
            x = y;
            y = z;
        }
        if (a != 1) throw new IllegalStateException("noninvertible scale");
        return (x + mod) % mod;
    }

    static long solve(long n) {
        long term = 1, den = 1, sum = 0;
        for (long m = 1; 2*m <= n; ++m) {
            long u = m + 1;
            long scale = u*u % mod;
            long weight = 2*m < n ? (u + 4*m)*u % mod : scale;
            sum = (sum*scale + term*weight) % mod;
            den = den*scale % mod;
            term = 4 * term * (2*m+1) % mod * (2*m+1) % mod;
        }
        return 2 * sum % mod * inverse(den) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
