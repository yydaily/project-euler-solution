class Solver {
    static final long MOD = 1000000000;

    static long expected(long k, long a, long b, long c, long crossings, long power) {
        // Directed walks b -> a and a -> c, plus the extra round trips.
        long first = (b-a)*(2*k-a-b)+(c-a)*(a+c-2);
        long extra = (k-1)*(c-a)%MOD*(crossings+power-3)%MOD;
        return ((first+extra)%MOD+MOD)%MOD;
    }

    static long solve(int limit) {
        long k = 1, a = 1, b = 1, c = 1, power = 1;
        long cross = 1, same = 0, total = 0;
        for (int n = 1; n <= limit; n++) {
            k = k*10%MOD;
            a = a*3%MOD;
            b = b*6%MOD;
            c = c*9%MOD;
            power = power*2%MOD;
            total += expected(k,a,b,c,cross,power);
            long next = (cross+same)%MOD;
            same = 2*cross%MOD;
            cross = next;
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(10000));
    }
}
