class Solver {
    static int solve(int n, int k) {
        if (n < 3) return n == 2 ? 1 : 0;
        final int mod = 1000000007;
        int length = (n + 1) / 2, size = 1;
        while (size < length) size *= 2;
        boolean[] composite = new boolean[length];
        int[] f = new int[size];
        for (int p = 3; p * p <= n; p += 2)
            if (!composite[p / 2])
                for (int i = p * p / 2; i < length; i += p) composite[i] = true;
        for (int i = 1; i < length; ++i)
            if (!composite[i]) f[i] = 1;
        ++f[1];  // 2 and 3 both map to 1
        for (int bit = 1; bit < size; bit *= 2)
            for (int base = bit; base < size; base += 2*bit)
                for (int i = base; i < base+bit; ++i)
                    f[i] += f[i-bit];

        // Every positive count is below the prime modulus, so its power is nonzero.
        int[] powers = new int[f[size-1]+1];
        for (int i = 0; i < size; ++i) {
            int v = f[i];
            if (v > 0 && powers[v] == 0) {
                long x = v, y = 1;
                for (int e = k; e > 0; e >>= 1) {
                    if ((e & 1) != 0) y = y*x % mod;
                    x = x*x % mod;
                }
                powers[v] = (int)y;
            }
            f[i] = powers[v];
        }
        for (int bit = 1; bit < size; bit *= 2)
            for (int base = bit; base < size; base += 2*bit)
                for (int i = base; i < base+bit; ++i) {
                    f[i] -= f[i-bit];
                    if (f[i] < 0) f[i] += mod;
                }
        long total = 0;
        for (int i = 1; i < length; ++i)
            if (!composite[i]) total += f[i];
        return (int) (total % mod);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 999983));
    }
}
