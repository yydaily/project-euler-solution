class Solver {
    static final long MOD = 1000000087;

    static long solve(int n) {
        int root = (int)Math.sqrt(n);
        int[] factor = new int[root+1];
        java.util.Arrays.fill(factor, 1);
        for (int p = 2; p <= root; ++p)
            if (factor[p] != 0)
                for (int j = p*p; j <= root; j += p) factor[j] = 0;

        int size = Math.max(8192, root);
        int[] num = new int[size], den = new int[size], rest = new int[size];
        long product = 1, denominator = 1, total = 0;
        for (int start = 2; start <= n; start += size) {
            int length = Math.min(size, n+1-start);
            for (int k = 0; k < length; ++k) {
                num[k] = den[k] = 1;
                rest[k] = start+k;
            }
            for (int p = 2; p <= root; ++p) {
                long weight = factor[p];
                if (weight == 0) continue;
                for (int k = (p-start%p)%p; k < length; k += p) {
                    den[k] = (int)(den[k]*weight%MOD);
                    int x = rest[k]/p;
                    weight += 2;
                    while (x%p == 0) {
                        x /= p;
                        weight += 2;
                    }
                    rest[k] = x;
                    num[k] = (int)(num[k]*weight%MOD);
                }
                factor[p] = (int)weight;
            }
            for (int k = 0; k < length; ++k) {
                long a = num[k], b = den[k];
                if (rest[k] > 1) {
                    // The remaining prime exceeds sqrt(n), so its square never occurs.
                    int weight = 1+2*((start+k)/rest[k]);
                    a = a*weight%MOD;
                    b = b*(weight-2)%MOD;
                }
                product = product*a%MOD;
                denominator = denominator*b%MOD;
                total = (total*b+product)%MOD;
            }
        }
        // The modulus is prime; invert the common denominator just once.
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e % 2 == 1) total = total * denominator % MOD;
            denominator = denominator * denominator % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
