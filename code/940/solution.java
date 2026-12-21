class Solver {
    static final long mod = 1123581313;

    static class Pair {
        long a, b;
        Pair(long a, long b) {
            this.a = a;
            this.b = b;
        }
    }

    static Pair multiply(Pair x, Pair y) {
        long cross = x.b*y.b % mod;
        return new Pair((x.a*y.a+cross) % mod, (x.a*y.b+x.b*y.a+3*cross) % mod);
    }

    static Pair powers(Pair base, int k) {
        Pair prev = base, curr = base, sum = new Pair(0, 0);
        for (int i = 2; i <= k; ++i) {
            sum.a = (sum.a+curr.a) % mod;
            sum.b = (sum.b+curr.b) % mod;
            Pair next = multiply(prev, curr);
            prev = curr;
            curr = next;
        }
        return sum;
    }

    static long solve(int k) {
        return multiply(powers(new Pair(0, 1), k), powers(new Pair(mod-1, 1), k)).b;
    }

    public static void main(String[] args) {
        System.out.println(solve(50));
    }
}
