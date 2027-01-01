class Solver {
    static final long MOD = 1111124111, P = 998244353, Q = 1004535809, R = 469762049;

    static long power(long a, long e, long p) {
        long result = 1;
        while (e > 0) {
            if (e%2 == 1) result = result*a % p;
            a = a*a % p;
            e /= 2;
        }
        return result;
    }

    static void transform(long[] a, long p, boolean inverse) {
        int size = a.length;
        for (int i = 1, j = 0; i < size; ++i) {
            int bit = size/2;
            while ((j & bit) != 0) {
                j ^= bit;
                bit /= 2;
            }
            j ^= bit;
            if (i < j) {
                long temp = a[i];
                a[i] = a[j];
                a[j] = temp;
            }
        }
        for (int half = 1; half < size; half *= 2) {
            long step = (p-1)/(2*half);
            long root = power(3, inverse ? p-1-step : step, p);
            for (int i = 0; i < size; i += 2*half) {
                long w = 1;
                for (int j = i; j < i+half; ++j) {
                    long x = a[j], y = a[j+half]*w % p;
                    a[j] = x+y >= p ? x+y-p : x+y;
                    a[j+half] = x < y ? x-y+p : x-y;
                    w = w*root % p;
                }
            }
        }
        if (inverse) {
            long scale = power(size, p-2, p);
            for (int i = 0; i < size; ++i) a[i] = a[i]*scale % p;
        }
    }

    // Return one half of the cyclic convolution of length 2*m.
    static long[] product(long[] a, long[] b, int m, int start) {
        long[][] residues = new long[3][m];
        long[] primes = {P, Q, R};
        for (int j = 0; j < 3; ++j) {
            long p = primes[j];
            long[] x = new long[2*m], y = new long[2*m];
            for (int i = 0; i < a.length && i < 2*m; ++i) x[i] = a[i] % p;
            for (int i = 0; i < m; ++i) y[i] = b[i] % p;
            transform(x, p, false);
            transform(y, p, false);
            for (int i = 0; i < 2*m; ++i) x[i] = x[i]*y[i] % p;
            transform(x, p, true);
            for (int i = 0; i < m; ++i) residues[j][i] = x[start+i];
        }
        long invP = power(P, Q-2, Q), invPQ = power(P*Q % R, R-2, R);
        long[] result = new long[m];
        for (int i = 0; i < m; ++i) {
            long x = residues[0][i], y = residues[1][i], z = residues[2][i];
            long t = (y-x+Q)*invP % Q;
            long pair = x+P*t;
            long u = (z-pair%R+R)*invPQ % R;
            result[i] = (pair+(P*Q % MOD)*u) % MOD;
        }
        return result;
    }

    static long solve(int n) {
        int size = 1;
        while (size <= n) size *= 2;
        long[] coeff = new long[size], f = new long[size];
        long prev = 0, term = 1;
        for (int k = 1; k <= n; ++k) {
            for (int j = k; j <= n; j += k) coeff[j] += term;
            long next = (prev-term+MOD) % MOD;
            prev = term;
            term = next;
        }
        for (int i = 1; i <= n; ++i) coeff[i] %= MOD;

        // Extend the inverse of 1-coeff from m to 2*m terms.
        f[0] = 1;
        for (int m = 1; m < size; m *= 2) {
            long[] residual = product(coeff, f, m, m);
            long[] high = product(residual, f, m, 0);
            for (int i = 0; i < m; ++i) f[m+i] = high[i];
        }
        return f[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
