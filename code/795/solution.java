class Solver {
    static long solve(int n) {
        int limit = n/2, root = (int)Math.sqrt(n);
        boolean[] composite = new boolean[root+1];
        for (int p = 2; p*p <= root; ++p)
            if (!composite[p])
                for (int j = p*p; j <= root; j += p) composite[j] = true;

        int size = Math.max(8192, root);
        long[] weight = new long[size];
        int[] rest = new int[size];
        long odd = (n+1)/2, total = -odd*odd;
        for (int start = 1; start <= limit; start += size) {
            int length = Math.min(size, limit+1-start);
            for (int k = 0; k < length; ++k) weight[k] = rest[k] = 2*(start+k);
            for (int p = 2; p <= root; ++p) {
                if (composite[p]) continue;
                int step = p == 2 ? 1 : p;
                for (int k = (step-start%step)%step; k < length; k += step) {
                    long value = weight[k]-weight[k]/p;
                    int x = rest[k]/p;
                    // Each pair of copies of p contributes one p to the root.
                    while (x%p == 0) {
                        value *= p;
                        x /= p;
                        if (x%p != 0) break;
                        x /= p;
                    }
                    weight[k] = value;
                    rest[k] = x;
                }
            }
            for (int k = 0; k < length; ++k) {
                long value = weight[k];
                if (rest[k] > 1) value -= value/rest[k];
                long count = limit/(start+k);
                total += value*(count*(count+1)/2);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(12345678));
    }
}
