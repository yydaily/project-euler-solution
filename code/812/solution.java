class Solver {
    static final int MOD = 998244353;

    static int add(int x, int y) {
        int s = x+y;
        return s >= MOD ? s-MOD : s;
    }

    static int solve(int n) {
        // Powers of two: track the parity of the multiplicity at zero.
        int[] even = new int[n+1], odd = new int[n+1], f = new int[n+1];
        even[0] = 1;
        for (int w = 2; w <= n; w *= 2) {
            for (int i = w; i <= n; ++i) {
                even[i] = add(even[i], odd[i-w]);
                odd[i] = add(odd[i], even[i-w]);
            }
        }
        f[0] = 1;
        for (int i = 1; i <= n; ++i) f[i] = add(even[i], odd[i-1]);
        for (int w = 1; w <= 2; ++w) {
            for (int i = w; i <= n; ++i) f[i] = add(f[i], f[i-w]);
        }

        int limit = 8*n;
        int[] phi = new int[limit+1];
        for (int i = 1; i <= limit; ++i) phi[i] = i;
        for (int p = 2; p <= limit; ++p) {
            if (phi[p] != p) continue;
            for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;
        }
        // Each odd part contributes a chain of doubling weights.
        for (int m = 3; m <= limit; m += 2) {
            for (int w = phi[m]/2; w <= n; w *= 2) {
                for (int i = w; i <= n; ++i) f[i] = add(f[i], f[i-w]);
            }
        }
        return f[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
