class Solver {
    static final long mod = 1234567891;

    // A pair represents x + y*sqrt(2).
    static class Pair {
        long x, y;
        Pair(long x, long y) {
            this.x = x;
            this.y = y;
        }
    }

    static Pair mul(Pair a, Pair b) {
        return new Pair((a.x*b.x + 2*a.y*b.y)%mod, (a.x*b.y + a.y*b.x)%mod);
    }

    static Pair power(Pair a, long e) {
        Pair result = new Pair(1, 0);
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = mul(result, a);
            a = mul(a, a);
        }
        return result;
    }

    static long solve(long digits) {
        final long inv2 = (mod+1)/2, inv3 = (2*mod+1)/3;
        long m = (power(new Pair(10,0), digits/2).x*inv2 + mod-1)%mod;
        long first = (4*m*m%mod + 15*m + 17)%mod*m%mod*inv3%mod;

        double root = Math.sqrt(2.0);
        long j = (long)((digits*Math.log(10.0)-Math.log((4+3*root)/4))/Math.log(3+2*root));
        Pair p = power(new Pair(1,1), 2*j+1);
        long second = (2*p.x + 3*p.y + mod-5)%mod*inv2%mod;
        return (first + second + mod-12)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
