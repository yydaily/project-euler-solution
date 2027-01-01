class Solver {
    static long solve(int n) {
        final long mod = 900497239, inv21 = 471689030;
        if (n < 2) return 0;
        long x = 1, base = 2;
        for (int k = n/2; k > 0; k >>= 1) {
            if ((k & 1) != 0) x = x*base % mod;
            base = base*base % mod;
        }
        // y = 2^n and z = 8^floor(n/2).
        long square = x*x % mod;
        long y = square*(1+n%2) % mod, z = square*x % mod;
        long scaled = 7*(y*y % mod - 1) - 42*(y-1) + 9*(z-1) + 21*(n%2)*z;
        return (scaled % mod + mod) * inv21 % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
