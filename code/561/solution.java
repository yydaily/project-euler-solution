class Solver {
    static long factorialTwos(long n) {
        return n-Long.bitCount(n);
    }

    static long solve(long n) {
        return 904961*factorialTwos((n+1)/2)+factorialTwos(n/2);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
