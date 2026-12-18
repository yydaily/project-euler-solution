class Solver {
    static long squares(long n) {
        // Polynomial differences also work across negative indices.
        return n * (n + 1) * (2 * n + 1) / 6;
    }

    static long solve(int length) {
        int seed = 123456;
        long mass = 0, moment = 0, initial = 0;
        for (int i = 1; i <= length; ++i) {
            seed = (seed >> 1) ^ ((seed & 1) == 1 ? 926252 : 0);
            long beans = (seed & 2047) + 1;
            mass += beans;
            moment += i * beans;
            initial += i * i * beans;
        }
        // A consecutive interval of mass+1 bowls, with one missing bean.
        long offset = moment - mass * (mass - 1) / 2;
        long rem = (offset % mass + mass) % mass;
        long left = (offset - rem) / mass;
        long right = left + mass, gap = right - rem;
        long after = squares(right) - squares(left - 1) - gap * gap;
        return (after - initial) / 2;
    }

    public static void main(String[] args) {
        System.out.println(solve(1500));
    }
}
