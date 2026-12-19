class Solver {
    static long extend(long x, long y, long q, long bound) {
        // z >= x*q, so this test bounds both products before multiplication.
        if (x > bound/x/q) return 0;
        long z = 2*x*q + y;
        return z <= (bound-q)/x ? visit(x, z, q, bound) : 0;
    }

    static long visit(long b, long c, long delta, long bound) {
        // Twice the area equals b*c + delta. Children have a larger maximum.
        long twice = b*c + delta;
        long plus = twice + b*c;
        return twice/2 + extend(b, c, plus, bound)
            + extend(c, b, plus, bound) + extend(c, -b, delta, bound);
    }

    static long solve(long limit) {
        long answer = 0;
        for (long b = 2; b*(2*b*b+1) <= 2*limit; b += 2)
            answer += visit(b, 2*b*b, b, 2*limit);
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
