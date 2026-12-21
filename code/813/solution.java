class Solver {
    static final long MOD = 1000000007;

    static long solve(int exponent, int shifts) {
        int[] coeff = new int[3*exponent+1];
        coeff[0] = 1;
        int degree = 0;
        for (int step = 1; step <= exponent; step *= 2) {
            if ((exponent & step) == 0) continue;
            for (int i = degree; i >= 0; --i) {
                coeff[i+step] ^= coeff[i];
                coeff[i+3*step] ^= coeff[i];
            }
            degree += 3*step;
        }

        long base = 2;
        for (int i = 0; i < shifts; ++i) base = base*base%MOD;
        long value = 0;
        for (int i = degree; i >= 0; --i) value = (value*base+coeff[i])%MOD;
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(6561, 52));
    }
}
