class Solver {
    static final long MOD = 1234567890;

    static long solve(long n) {
        long[] cnt = new long[64];
        int size = 0;
        for (long x = n; x > 0; x /= 2) cnt[size++] = (x-x/2)%MOD;

        long v = n%MOD;
        long winning = v*v%MOD*v%MOD;
        for (int i = 0; i < size; i++) {
            for (int j = 0; j < size; j++) {
                int k = i^j; // Only this third value gives a losing position.
                if (k < size) winning = (winning-cnt[i]*cnt[j]%MOD*cnt[k])%MOD;
            }
        }
        return (winning+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(123456787654321L));
    }
}
