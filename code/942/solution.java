class Solver {
    static long solve(int q) {
        final long mod = 1000000007;
        byte[] bits = new byte[(q+7)/8];
        bits[0] = 2;
        for (long i = 1; i <= q/2; ++i) {
            int pos = (int)(i*i%q) + 1;
            if (pos < q) bits[pos/8] |= 1 << (pos%8);
        }

        int top = (q-1)/8, high = 1 << ((q-1)%8);
        int mask = (bits[top] & high) != 0 ? 255 : 0;
        long value = (bits[top] ^ mask) & (2*high-1);
        for (int i = top-1; i >= 0; --i)
            value = (256*value + ((bits[i] ^ mask) & 255)) % mod;
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(74207281));
    }
}
