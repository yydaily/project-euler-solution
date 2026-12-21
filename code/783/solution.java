class Solver {
    static long roundedExpectation(long n, long k) {
        long pairs = k*n*(2*k-1)*(2*k*n+k-3);
        long denominator = 3*(k*n+k-1);
        return k*n + (pairs+denominator/2)/denominator;
    }

    public static void main(String[] args) {
        System.out.println(roundedExpectation(1000000,10));
    }
}
