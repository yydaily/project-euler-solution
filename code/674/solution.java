import java.util.*;
import java.nio.file.*;

class Solver {
    static final long MOD = 1000000000;
    static int epoch = 0, pos = 0;

    static class Node {
        Node left, right, parent;
        int linked = 0, visited = 0;
        long value = 0;
    }

    static Map<String, Node> variables = new HashMap<>();

    static Node parse(String s) {
        if (s.charAt(pos) == 'I') {
            pos += 2;
            Node p = new Node();
            p.left = parse(s);
            ++pos;
            p.right = parse(s);
            ++pos;
            return p;
        }
        int start = pos;
        while (pos < s.length() && Character.isLowerCase(s.charAt(pos))) ++pos;
        String name = s.substring(start, pos);
        variables.putIfAbsent(name, new Node());
        return variables.get(name);
    }

    static Node root(Node p) {
        while (p.linked == epoch) {
            if (p.parent.linked == epoch) p.parent = p.parent.parent;
            p = p.parent;
        }
        return p;
    }

    static void unify(Node a, Node b) {
        a = root(a);
        b = root(b);
        if (a == b) return;
        if (a.left == null) {
            Node tmp = a;
            a = b;
            b = tmp;
        }
        b.linked = epoch;
        b.parent = a;
        if (b.left != null) {
            unify(a.left, b.left);
            unify(a.right, b.right);
        }
    }

    static long evaluate(Node p) {
        p = root(p);
        if (p.left == null) return 0;
        if (p.visited == epoch) return p.value;
        p.visited = epoch;
        p.value = -1;
        long x = evaluate(p.left);
        if (x < 0) return -1;
        long y = evaluate(p.right);
        if (y < 0) return -1;
        long s = 1+x+y;
        p.value = (s*s+y-x) % MOD;
        return p.value;
    }

    static long solve() throws Exception {
        List<Node> roots = new ArrayList<>();

        for (String line : Files.readAllLines(Path.of("0674_i_expressions.txt"))) {
            pos = 0;
            roots.add(parse(line));
        }
        long total = 0;
        for (int i = 0; i < roots.size(); ++i)
            for (int j = 0; j < i; ++j) {
                ++epoch;
                Node a = roots.get(i);
                unify(a, roots.get(j));
                long v = evaluate(a);
                if (v > 0) total += v;
            }
        return total % MOD;
    }

    public static void main(String[] args) throws Exception {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve());
    }
}
