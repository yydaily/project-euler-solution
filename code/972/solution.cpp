#include <iostream>
#include <vector>
#include <unordered_map>
using I = long long;
struct Point {
    I x, y, z;
    Point(I x, I y, I z) : x(x), y(y), z(z) {}
};

I gcd(I u, I v) {
    while (v != 0) {
        I rem = u % v;
        u = v;
        v = rem;
    }
    return u < 0 ? -u : u;
}

I solve(int n) {
    std::vector<Point> fractions, points;
    for (int b = 1; b <= n; ++b)
        for (int a = 1-b; a < b; ++a)
            if (gcd(a,b) == 1) fractions.push_back(Point(a,b,0));
    for (Point f : fractions) {
        for (Point g : fractions) {
            I x = f.x*g.y, y = f.y*g.x, z = f.y*g.y;
            if (x*x+y*y < z*z) points.push_back(Point(x*z,y*z,x*x+y*y+z*z));
        }
    }
    I total = 0;
    for (Point p : points) {
        if (p.x < 0 || p.x > p.y) continue;
        int orbit = p.y == 0 ? 1 : (p.x == 0 || p.x == p.y ? 4 : 8);
        std::unordered_map<I,int> counts;
        for (Point q : points) {
            I u = q.x*p.z-p.x*q.z, v = q.y*p.z-p.y*q.z;
            if (u == 0 && v == 0) continue;
            I scale = gcd(u,v);
            if (u < 0 || (u == 0 && v < 0)) scale = -scale;
            I key = ((u/scale) << 32) + v/scale;
            total += 2*orbit*counts[key]++;
        }
    }
    return total;
}

int main() {
    std::cout << solve(12) << '\n';
}
