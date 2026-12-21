class Solver {
    static final int SIDE = 50515093;

    static long solve(int t) {
        int[][] events = new int[2*t][4];
        int[] ys = new int[2*t+2];
        ys[1] = SIDE;
        long s = 290797;
        int[] c = new int[4];
        for (int i = 0; i < t; ++i) {
            for (int j = 0; j < 4; ++j) {
                c[j] = (int)s;
                s = s*s % SIDE;
            }
            int l = Math.min(c[2],c[3]), r = Math.max(c[2],c[3])+1;
            ys[2*i+2] = l;
            ys[2*i+3] = r;
            events[2*i] = new int[]{Math.min(c[0],c[1]),l,r,1};
            events[2*i+1] = new int[]{Math.max(c[0],c[1])+1,l,r,11};
        }
        java.util.Arrays.sort(events, (a,b) -> Integer.compare(a[0],b[0]));
        java.util.Arrays.sort(ys);
        int size = 0, base = 1;
        for (int y : ys)
            if (size == 0 || y != ys[size-1]) ys[size++] = y;
        while (base < size-1) base *= 2;
        int[] shift = new int[2*base], counts = new int[24*base];
        for (int i = 0; i < size-1; ++i) counts[12*(base+i)] = ys[i+1]-ys[i];
        for (int i = base-1; i > 0; --i) counts[12*i] = counts[24*i]+counts[24*i+12];

        long total = 0;
        int prev = 0;
        for (int[] e : events) {
            for (int k = 0; k < 12; ++k)
                total += (long)(e[0]-prev)*counts[12+k]*((k+shift[1]+11)%12+1);
            prev = e[0];
            int left = base + java.util.Arrays.binarySearch(ys,0,size,e[1]);
            int right = base + java.util.Arrays.binarySearch(ys,0,size,e[2]);
            int a = left/2, b = (right-1)/2;
            while (left < right) {
                if (left%2 == 1) {
                    shift[left] = (shift[left]+e[3])%12;
                    ++left;
                }
                if (right%2 == 1) {
                    --right;
                    shift[right] = (shift[right]+e[3])%12;
                }
                left /= 2;
                right /= 2;
            }
            // A node stores its histogram before applying its own shift.
            for (; a > 0; a /= 2, b /= 2) {
                for (int j = 0; j < (a == b ? 1 : 2); ++j) {
                    int node = j == 0 ? a : b;
                    int u = 2*node, v = u+1;
                    for (int k = 0; k < 12; ++k)
                        counts[12*node+k] = counts[12*u+(k+12-shift[u])%12]
                                          + counts[12*v+(k+12-shift[v])%12];
                }
            }
        }
        return total + (long)(SIDE-prev)*12*SIDE;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
