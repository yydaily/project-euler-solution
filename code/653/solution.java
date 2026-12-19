class Solver {
    static long distance(long length, int n, int j) {
        int west = 0;
        long r = 6563116;
        for (int i = 0; i < n; ++i) {
            if (r > 10000000) ++west;
            r = r*r%32745673;
        }

        boolean backwards = j <= west;
        int rank = backwards ? west-j+1 : j-west;
        long x = 0;
        r = 6563116;
        for (int i = 0; i < n; ++i) {
            x += r%1000+1;
            if ((r > 10000000) == backwards && --rank == 0)
                return length-20*j+10+(backwards ? x : -x);
            r = r*r%32745673;
        }
        throw new IllegalArgumentException("invalid marble index");
    }

    public static void main(String[] args) {
        System.out.println(distance(1000000000, 1000001, 500001));
    }
}
