class Solver {
    static long solve(int q) {
        final long mod = 1000000007;
        byte[] square = new byte[q];
        for (long i = 1; i <= q/2; ++i) square[(int)(i*i%q)] = 1;

        // For q = 1 (mod 4), the wrapped bit and the constant carry to bit 1.
        int complement = square[q-2];
        long value = 0;
        for (int i = q-1; i >= 0; --i) {
            int bit = i < 2 ? i : square[i-1];
            value = (2*value + (bit ^ complement)) % mod;
        }
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(74207281));
    }
}
