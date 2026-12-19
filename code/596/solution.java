class Solver {
    static final long MOD = 1000000007;

    static long divisorSum(long x, long root) {
        long total = 0;
        for (long i = 1; i <= root; ++i) {
            long q = x/i%MOD;
            total = (total + i*q + q*(q+1)/2)%MOD;
        }
        long overlap = root*(root+1)/2%MOD*root%MOD;
        return (total + MOD - overlap)%MOD;
    }

    static long solve(long r) {
        long sum = divisorSum(r*r, r) - 4*divisorSum(r*r/4, r/2);
        return (1 + 8*sum + 32*MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
