#include <iostream>
#include <vector>
#include <map>
#include <numeric>
using Int = long long;
struct Paths { Int count = 1, inside = 0; };

Int inverse(Int a, Int n) {
    Int x = 1, y = 0, b = n;
    while (b > 0) {
        Int q = a/b;
        Int r = a-q*b, t = x-q*y;
        a = b;
        b = r;
        x = y;
        y = t;
    }
    return a == 1 ? (x+n)%n : 0;
}

Int solve(int n) {
    std::vector<bool> allowed(n+1), composite(n+1);
    allowed[1] = allowed[2] = true;
    for (Int p = 3; p <= n; p += 2) {
        if (composite[p]) continue;
        for (Int j = p*p; j <= n; j += 2*p) composite[j] = true;
        if (p%4 != 1) continue;
        for (Int v = p; v <= n; v *= p) {
            allowed[v] = true;
            if (2*v <= n) allowed[2*v] = true;
        }
    }
    std::map<Int, std::pair<Int,Int>> triangles;
    for (Int u = 1; u*u <= n; ++u) {
        for (Int w = 1; w < u && u*u+w*w <= n; ++w) {
            Int v = u*u+w*w;
            if (!allowed[v] || std::gcd(u,w) != 1) continue;
            Int r = w*inverse(u,v)%v;
            if (r > v-r) r = v-r;
            Int a = (r*r+1)/v, b = ((v-r)*(v-r)+1)/v;
            if (allowed[a] && allowed[b]) triangles[v] = {a,b};
        }
    }
    std::map<Int,Paths> paths;
    auto get = [&](Int key) {
        auto it = paths.find(key);
        return it == paths.end() ? Paths{} : it->second;
    };
    Int total = 0;
    for (auto it = triangles.rbegin(); it != triangles.rend(); ++it) {
        Int v = it->first, a = it->second.first, b = it->second.second;
        // Each key encodes an edge with its smaller endpoint first.
        Paths x = get(a*n+v), y = get(b*n+v);
        Paths& z = paths[a*n+b];
        Int count = x.count*y.count;
        Int inside = x.count*y.inside+y.count*x.inside+v*count;
        total += z.count*inside+count*(z.inside+(a+b)*z.count);
        z.count += count;
        z.inside += inside;
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
