class Solver {
    static final long MOD = 1000000007;

    static long power2(long e) {
        long x = 2, y = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) y = y*x % MOD;
            x = x*x % MOD;
        }
        return y;
    }

    static long geometric(long base, long q) {
        long block = 1, total = 0;
        for (; q > 0; q /= 2) {
            if (q % 2 == 1) total = (total*base + block) % MOD;
            block = block * (1 + base) % MOD;
            base = base*base % MOD;
        }
        return total;
    }

    static long quotient(long u, long v) {
        return power2(u%v) * geometric(power2(v), u/v) % MOD;
    }

    // Powers 2^u, 2^v and the coefficients of the final count.
    static class State {
        long x, y, a, b;
    }

    static State lift(long u, long v) {
        if (v == 1) {
            State s = new State();
            s.x = power2(u);
            s.y = 2;
            s.b = 1;
            return s;
        }
        State s = lift(v, u%v);
        long q = s.y * geometric(s.x, u/v) % MOD;
        long first = (q*(s.x-1)+s.y) % MOD;
        long last = (s.a+q*s.b) % MOD;
        s.y = s.x;
        s.x = first;
        s.a = s.b;
        s.b = last;
        return s;
    }

    static long pours(long u, long v) {
        State s = lift(u, v);
        return (2*(s.a+s.b) + MOD - 2) % MOD;
    }

    static long solve(int limit) {
        boolean[] composite = new boolean[limit];
        java.util.ArrayList<Long> powers = new java.util.ArrayList<>();
        long total = 0;
        for (int p = 2; p < limit; ++p) {
            if (composite[p]) continue;
            for (int j = p*p; j < limit; j += p) composite[j] = true;
            long u = (long)p*p*p*p*p;
            for (long v : powers) total += pours(u, v);
            powers.add(u);
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
