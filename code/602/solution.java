class Solver {
    static final long MOD = 1000000007;

    static long coefficient(int n, int k) {
        long[] inverse = new long[k+1];
        inverse[1] = 1;
        long choose = 1, total = 0;
        for (int j = 0; j < k; ++j) {
            long base = k-j, power = 1;
            for (int e = n; e > 0; e >>= 1) {
                if ((e & 1) != 0) power = power*base%MOD;
                base = base*base%MOD;
            }
            total = (total + choose*power)%MOD;
            int i = j+1;
            if (i > 1) inverse[i] = MOD - (MOD/i)*inverse[(int)(MOD%i)]%MOD;
            choose = (MOD-choose)*(n+1-j)%MOD*inverse[i]%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(coefficient(10000000, 4000000));
    }
}
