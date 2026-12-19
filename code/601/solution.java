class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve() {
        long multiple = 1, total = 0;
        for (int s = 1; s <= 31; ++s) {
            long upper = (1L << (2*s)) - 2;
            long next = multiple/gcd(multiple, s+1)*(s+1);
            total += upper/multiple - upper/next;
            multiple = next;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
