class Solver {
    static final long MOD = 1000000007;

    static long modPower(long base, int exponent) {
        long result = 1;
        for (; exponent > 0; exponent >>= 1) {
            if ((exponent & 1) != 0) result = result*base%MOD;
            base = base*base%MOD;
        }
        return result;
    }

    static long coefficient(int n, int k) {
        if (k == 0) return 0;
        long total = modPower(k,n), falling = 1, factorial = 1;
        for (int j = 1; j < k; ++j) {
            // Keep the partial sum multiplied by j!, clearing all denominators.
            falling = (MOD-falling)*(n+2-j)%MOD;
            factorial = factorial*j%MOD;
            total = (total*j + falling*modPower(k-j,n))%MOD;
        }
        return total*modPower(factorial, (int)(MOD-2))%MOD;
    }

    public static void main(String[] args) {
        System.out.println(coefficient(10000000, 4000000));
    }
}
