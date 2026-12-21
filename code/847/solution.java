class Solver {
    static final long mod = 1000000007, inv6 = 166666668;

    static long failures(long capacity, long n) {
        long half = capacity/2;
        if (n <= half || capacity <= 2) return 0;
        long extra = n-half;
        long m = extra > half/2 ? (extra-half/2)%mod : 0;
        long center = m*(m-1)%mod*(4*m+1)%mod*inv6%mod;
        return (3*failures(half,extra)+center)%mod;
    }

    static long triples(long n) {
        n %= mod;
        return (n+1)*(n+2)%mod*(n+3)%mod*inv6%mod;
    }

    static long solve(long n) {
        long total = 0, k = 1;
        for (long half = 1; half < n; half *= 2, ++k) {
            long end = n < 2*half ? n : 2*half;
            long count = (triples(end)-triples(half)+mod)%mod;
            total = (total + k*count + failures(2*half,end))%mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1111111111111111111L));
    }
}
