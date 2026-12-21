class Solver {
    static final long mod = 1000000000;

    static long f(long x) {
        return x*(x+1) % mod;
    }

    static long solve() {
        int x = 42;
        long base = f(x), value = 1;
        for (int e = x; e > 0; e /= 2) {
            if (e % 2 == 1) value = value*base % mod;
            base = base*base % mod;
        }
        return f(f(value));
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
