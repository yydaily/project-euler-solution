class Solver {
    static final long mod = 1000000000;

    static long f(long x) {
        return x*(x+1) % mod;
    }

    static long h(long x) {
        return f(f(x*f(x) % mod));
    }

    static long solve() {
        return h(h(1));
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
