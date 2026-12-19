class Solver {
    static final int MOD = 1001001011;

    static long power(long a, int e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a % MOD;
            a = a*a % MOD;
        }
        return result;
    }

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a%b);
    }

    static class Type {
        int[] parts;
        int low;
        long weight;
    }


    static void generate(int n, int start, int copies, long z, Type t, java.util.List<Type> out) {
        if (n == 0) {
            t.weight = power(z, MOD-2);
            t.low = 32;
            for (int x : t.parts) if ((x & -x) < t.low) t.low = x & -x;
            out.add(t);
            return;
        }
        for (int x = start; x <= n; ++x) {
            int mult = x == start ? copies+1 : 1;
            Type next = new Type();
            next.parts = java.util.Arrays.copyOf(t.parts, t.parts.length+1);
            next.parts[t.parts.length] = x;
            generate(n-x, x, mult, z*(2*x*mult)%MOD, next, out);
        }
    }

    static long solve(int n) {
        var types = new java.util.ArrayList<Type>();
        Type empty = new Type();
        empty.parts = new int[0];
        generate(n, 1, 0, 1, empty, types);
        long total = 0;
        for (Type a : types) {
            for (Type b : types) {
                int exponent = a.low == b.low ? 1 : 0;
                for (int x : a.parts) {
                    if ((x & -x) < b.low) ++exponent;
                    for (int y : b.parts) exponent += gcd(x, y);
                }
                for (int y : b.parts) if ((y & -y) < a.low) ++exponent;
                total += a.weight*b.weight%MOD * power(2, exponent)%MOD;
            }
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(20));
    }
}
