class Solver {
    static final long MOD = 1000000007;

    static long[] multiply(long[] a, long[] b) {
        int size = a.length;
        long[] out = new long[size];
        for (int i = 0; i < size; ++i)
            for (int j = 0; j < size-i; ++j)
                out[i+j] = (out[i+j]+a[i]*b[j])%MOD;
        return out;
    }

    static long solve(int n, int k) {
        long[] inv = new long[n+1], exp = new long[n+1], h = new long[n+1];
        long[] derivative = new long[n+1], connected = new long[n+1];
        inv[1] = exp[0] = h[0] = 1;
        long families = 1, factorial = 1;
        for (int i = 1; i <= n; ++i) {
            if (i > 1) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
            exp[i] = exp[i-1]*inv[i]%MOD;
            factorial = factorial*i%MOD;
            families = 2*families*families%MOD;
            h[i] = families*exp[i]%MOD;
            // Coefficient comparison in z H' = H * (z log(H)').
            long v = i*h[i];
            for (int j = 1; j < i; ++j) v = (v-derivative[j]*h[i-j])%MOD;
            derivative[i] = (v+MOD)%MOD;
            connected[i] = derivative[i]*inv[i]%MOD;
        }
        --connected[1]; // exclude an unused label
        long[] power = connected;
        int bit = 1;
        while (2*bit <= k) bit *= 2;
        while (bit > 1) {
            bit /= 2;
            power = multiply(power, power);
            if ((k&bit) != 0) power = multiply(power, connected);
        }
        long total = 0;
        for (int i = 0; i <= n; ++i) total = (total+power[i]*exp[n-i])%MOD;
        return total*factorial%MOD*exp[k]%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 10));
    }
}
