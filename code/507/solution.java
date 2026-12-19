class Solver {
    static long norm(long[] a) {
        return Math.abs(a[0])+Math.abs(a[1])+Math.abs(a[2]);
    }

    static long shortest(long[] a, long[] b, long[] c) {
        while (true) {
            if (norm(a) > norm(b)) {
                long[] tmp = a;
                a = b;
                b = tmp;
            }
            if (norm(a) == 0) return 0;
            // The quotient accelerates the search. Both neighbours certify the minimum.
            int i = 0;
            for (int j = 1; j < 3; j++)
                if (Math.abs(a[j]) > Math.abs(a[i])) i = j;
            long q = (long)((double)b[i]/a[i]+((b[i]<0) == (a[i]<0) ? 0.5 : -0.5));
            for (int step = 0; step < 3; step++) {
                long k = step == 0 ? q : (step == 1 ? 1 : -1);
                for (int j = 0; j < 3; j++) c[j] = b[j]-k*a[j];
                if (norm(c) < norm(b)) break;
                if (step == 2) return norm(a);
            }
            long[] tmp = b;
            b = c;
            c = tmp;
        }
    }

    static long solve(int n) {
        long x = 0, y = 0, z = 1, total = 0;
        long[] r = new long[12], a = new long[3], b = new long[3], c = new long[3];
        for (int t = 0; t < n; t++) {
            for (int i = 0; i < 12; i++) {
                r[i] = y;
                long next = (x+y+z)%10000000;
                x = y;
                y = z;
                z = next;
            }
            a[0] = r[0]-r[1];
            a[1] = r[2]+r[3];
            a[2] = r[4]*r[5];
            b[0] = r[6]-r[7];
            b[1] = r[8]+r[9];
            b[2] = r[10]*r[11];
            total += shortest(a,b,c);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(20000000));
    }
}
