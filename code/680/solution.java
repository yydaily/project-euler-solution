class Solver {
    static final long MOD = 1000000000;

    static class Node {
        int left = 0, right = 0, priority = 0;
        long first = 0, last = 0, size = 0;
        boolean reversed = false;
    }

    static Node[] t;
    static int used, rest, suffix;

    static int create(long first, long last) {
        int i = ++used;
        t[i] = new Node();
        t[i].priority = (int)((48271L*t[i-1].priority+1) % 2147483647);
        t[i].first = first;
        t[i].last = last;
        t[i].size = Math.abs(last-first)+1;
        return i;
    }

    static void pull(int x) {
        Node p = t[x];
        p.size = t[p.left].size + t[p.right].size + Math.abs(p.last-p.first)+1;
    }

    static void flip(int x) {
        if (x == 0) return;
        Node p = t[x];
        int tmp = p.left;
        p.left = p.right;
        p.right = tmp;
        long start = p.first;
        p.first = p.last;
        p.last = start;
        p.reversed = !p.reversed;
    }

    static void push(int x) {
        if (t[x].reversed) {
            flip(t[x].left);
            flip(t[x].right);
            t[x].reversed = false;
        }
    }

    static int join(int x, int y) {
        if (x == 0 || y == 0) return x+y;
        if (t[x].priority > t[y].priority) {
            push(x);
            t[x].right = join(t[x].right, y);
            pull(x);
            return x;
        }
        push(y);
        t[y].left = join(x, t[y].left);
        pull(y);
        return y;
    }

    // Return the first k entries, leaving the rest in a second tree.
    static int cut(int x, long k) {
        if (x == 0) {
            rest = 0;
            return 0;
        }
        push(x);
        Node p = t[x];
        long before = t[p.left].size, after = p.size - t[p.right].size;
        if (k <= before) {
            int head = cut(p.left, k);
            p.left = rest;
            pull(x);
            rest = x;
            return head;
        }
        if (k >= after) {
            p.right = cut(p.right, k-after);
        } else {
            long sign = p.first <= p.last ? 1 : -1;
            long start = p.first + sign*(k-before);
            suffix = create(start, p.last);
            p.last = start-sign;
            rest = p.right;
            p.right = 0;
        }
        pull(x);
        return x;
    }

    static int split(int x, long k) {
        suffix = 0;
        int head = cut(x, k);
        rest = join(suffix, rest);
        return head;
    }

    static long score(int x, long offset) {
        if (x == 0) return 0;
        push(x);
        Node p = t[x];
        long i = offset + t[p.left].size;
        long len = Math.abs(p.last-p.first)+1;
        long sign = p.first <= p.last ? 1 : -1;
        long r = len % (2*MOD), s1 = r*(r-1)/2 % MOD;
        long s2 = s1*(2*r-1) % MOD * 666666667 % MOD;
        long value = (i%MOD)*(p.first%MOD) % MOD * (r%MOD) % MOD;
        value += (p.first+sign*i)%MOD*s1 + sign*s2;
        return (value + score(p.left, offset) + score(p.right, i+len)) % MOD;
    }

    static long solve(long n, int k) {
        t = new Node[2*k+2];
        t[0] = new Node();
        used = 0;
        int root = create(0, n-1);
        long a = 1, b = 1;
        for (int i = 0; i < k; ++i) {
            int left = split(root, Math.min(a, b));
            int mid = split(rest, Math.abs(a-b)+1);
            flip(mid);
            root = join(join(left, mid), rest);
            long next = (a+b)%n;
            b = (next+b)%n;
            a = next;
        }
        return (score(root, 0)+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L, 1000000));
    }
}
