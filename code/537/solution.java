class Solver {
    static final long MOD = 1004535809;

    static long power(long x, long e) {
        long value = 1;
        for (; e > 0; e >>= 1) {
            if ((e&1) != 0) value = value*x%MOD;
            x = x*x%MOD;
        }
        return value;
    }

    static void transform(long[] a, boolean inverse) {
        int n = a.length;
        for (int i = 1, j = 0; i < n; i++) {
            int bit = n >> 1;
            for (; (j&bit) != 0; bit >>= 1) j ^= bit;
            j ^= bit;
            if (i < j) {
                long t = a[i];
                a[i] = a[j];
                a[j] = t;
            }
        }
        for (int size = 2; size <= n; size *= 2) {
            long root = power(3, (MOD-1)/size);
            if (inverse) root = power(root, MOD-2);
            int half = size/2;
            for (int i = 0; i < n; i += size) {
                long w = 1;
                for (int t = i; t < i+half; t++) {
                    long x = a[t], y = a[t+half]*w%MOD;
                    a[t] = (x+y)%MOD;
                    a[t+half] = (x+MOD-y)%MOD;
                    w = w*root%MOD;
                }
            }
        }
        if (inverse) {
            long inv = power(n, MOD-2);
            for (int i = 0; i < n; i++) a[i] = a[i]*inv%MOD;
        }
    }

    static long solve(int n, int k) {
        int size = 1;
        while (size <= 2*n) size *= 2;
        long[] base = new long[size], a = new long[size];
        boolean[] composite = new boolean[300000];
        int last = 1, count = 0;
        for (int p = 2; p < 300000 && count <= n; ++p) {
            if (composite[p]) continue;
            base[count++] = p-last;
            last = p;
            if ((long)p*p < 300000)
                for (int j = p*p; j < 300000; j += p) composite[j] = true;
        }
        if (count <= n) throw new IllegalStateException("sieve too short");
        transform(base, false);
        a[0] = 1;
        // Consume one exponent bit at a time and truncate after each product.
        int bit = 1;
        while (bit <= k/2) bit *= 2;
        for (; bit > 0; bit >>= 1) {
            for (int pass = 0; pass <= ((k&bit) != 0 ? 1 : 0); ++pass) {
                transform(a, false);
                for (int i = 0; i < size; ++i)
                    a[i] = a[i]*(pass == 0 ? a[i] : base[i])%MOD;
                transform(a, true);
                for (int i = n+1; i < size; ++i) a[i] = 0;
            }
        }
        return a[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(20000, 20000));
    }
}
