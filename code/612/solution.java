class Solver {
    static long solve(int digits) {
        final long mod = 1000267129;
        long[] allowed = new long[1024];
        for (int mask = 1; mask < 1024; ++mask) {
            int size = Integer.bitCount(mask), first = size-(mask & 1);
            for (int j = 0; j < digits; ++j)
                allowed[mask] = (allowed[mask]*size + first)%mod;
        }
        long[] exact = allowed.clone();
        for (int bit = 1; bit < 1024; bit <<= 1)
            for (int mask = 0; mask < 1024; ++mask)
                if ((mask & bit) != 0)
                    exact[mask] = (exact[mask] + mod - exact[mask ^ bit])%mod;

        long total = allowed[1023], disjoint = 0;
        for (int mask = 1; mask < 1024; ++mask)
            disjoint = (disjoint + exact[mask]*allowed[1023 ^ mask])%mod;
        long ordered = (total*(total-1) + mod - disjoint)%mod;
        return ordered*((mod+1)/2)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(18));
    }
}
