class Solver {
    static final long MOD = 1000000007;
    static long[] fac, inv, two;

    static long coeff(int a, int b, int c) {
        if (a < 0 || b < 0 || c < 0 || a%2 != b%2 || b%2 != c%2) return 0;
        long sum = 0;
        for (int k = a%2; k <= a && k <= b && k <= c; k += 2) {
            int x = (a-k)/2, y = (b-k)/2, z = (c-k)/2;
            long v = fac[x+y+z+k]*two[k]%MOD*inv[k]%MOD;
            sum += v*inv[x]%MOD*inv[y]%MOD*inv[z]%MOD;
        }
        return sum%MOD;
    }

    static long count(int bits, int a, int b, int c) {
        if (bits == 0) {
            return coeff(a,b,c) + coeff(a-1,b,c) + coeff(a,b,c-1)
                 + coeff(a-1,b-1,c) + coeff(a,b-1,c-1) - coeff(a,b-2,c);
        }
        int t = bits & -bits;
        bits -= t;
        return (count(bits,a,b+t,c+t) + count(bits,a+t,b,c+t)
              + count(bits,a+t,b+t,c))%MOD;
    }

    static long solve(int n) {
        if (n%2 != 0) return 0;
        fac = new long[n+1];
        inv = new long[n+1];
        two = new long[n+1];
        fac[0] = two[0] = 1;
        for (int i = 1; i <= n; ++i) {
            fac[i] = fac[i-1]*i%MOD;
            two[i] = two[i-1]*2%MOD;
        }
        long base = fac[n];
        inv[n] = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 == 1) inv[n] = inv[n]*base%MOD;
            base = base*base%MOD;
        }
        for (int i = n; i > 0; --i) inv[i-1] = inv[i]*i%MOD;
        long num = (count(n/2,0,0,0)+MOD)%MOD;
        return num*(two[n]-1)%MOD*((MOD+1)/2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
