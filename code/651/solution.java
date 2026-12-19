class Solver {
    static final int MOD = 1000000007;

    static long power(long a, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static int phi(int x) {
        int result = x;
        for (int p = 2; p*p <= x; ++p) {
            if (x%p != 0) continue;
            result -= result/p;
            while (x%p == 0) x /= p;
        }
        return x == 1 ? result : result-result/x;
    }

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a%b);
    }

    // One family of cycles of a common length plus optional fixed points.
    static class Type {
        int weight, length, cycles, fixed;
        Type(int w, int l, int c, int f) {
            weight = w;
            length = l;
            cycles = c;
            fixed = f;
        }
    }

    static java.util.List<Type> types(int n) {
        var out = new java.util.ArrayList<Type>();
        for (int d = 1; d*d <= n; ++d) {
            if (n%d != 0) continue;
            out.add(new Type(phi(d), d, n/d, 0));
            if (d*d != n)
                out.add(new Type(phi(n/d), n/d, d, 0));
        }
        if (n%2 == 1) {
            out.add(new Type(n, 2, n/2, 1));
        } else {
            out.add(new Type(n/2, 2, n/2-1, 2));
            out.add(new Type(n/2, 2, n/2, 0));
        }
        return out;
    }

    static long patterns(int m, int a, int b) {
        var right = types(b);
        long total = 0;
        for (Type x : types(a)) {
            for (Type y : right) {
                long cycles = (long)x.cycles*y.cycles*gcd(x.length, y.length)
                            + (long)x.fixed*(y.cycles+y.fixed) + (long)y.fixed*x.cycles;
                long onto = 0, choose = 1;
                for (int j = 1; j <= m; ++j) {
                    choose = choose*(m-j+1)/j;
                    long term = choose%MOD*power(j, cycles)%MOD;
                    onto += (m-j)%2 == 0 ? term : -term;
                }
                total = (total+(long)x.weight*y.weight%MOD*(onto%MOD))%MOD;
            }
        }
        long order = (long)4*a*b%MOD;
        return (total+MOD)*power(order, MOD-2)%MOD;
    }

    static long solve() {
        int a = 2, b = 3;
        long total = 0;
        for (int i = 4; i <= 40; ++i) {
            total += patterns(i, a, b);
            int next = a+b;
            a = b;
            b = next;
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
