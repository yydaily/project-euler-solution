class Solver {
    static int solve(int target) {
        if (target == 1) return 2;
        --target;
        final int degree = 26;
        long[] bits = new long[1 << (degree-6)];
        for (int i = 1; i < (1 << degree); ++i) {
            if (((bits[i >> 6] >> (i & 63)) & 1) != 0) continue;
            int p = 2*i+1;
            if (--target == 0) return p;
            if (p >= (1 << (degree/2+1))) continue;

            // Odd cofactors follow Gray code. Store the product without bit 0.
            int product = i, size = 1 << (degree-(31-Integer.numberOfLeadingZeros(p)));
            for (int j = 1; j < size; ++j) {
                product ^= p*(j & -j);
                bits[product >> 6] |= 1L << (product & 63);
            }
        }
        throw new IllegalArgumentException("Increase degree");
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000));
    }
}
