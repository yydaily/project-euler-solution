#include <iostream>
#include <vector>
#include <map>
#include <iomanip>
#include <fstream>
#include <deque>
#include <cctype>
#include <stdexcept>

const long long MOD = 1000000000;
int epoch = 0, pos = 0;

struct Node {
    Node *left = nullptr, *right = nullptr, *parent = nullptr;
    int linked = 0, visited = 0;
    long long value = 0;
};

using Ref = Node*;
std::deque<Node> pool;
std::map<std::string, Ref> variables;

Ref parse(const std::string &s) {
    if (s[pos] == 'I') {
        pos += 2;
        pool.emplace_back(); Ref p = &pool.back();
        p->left = parse(s);
        ++pos;
        p->right = parse(s);
        ++pos;
        return p;
    }
    int start = pos;
    while (pos < (int)s.size() && std::islower(s[pos])) ++pos;
    auto name = s.substr(start, pos-start);
    if (!variables.count(name)) variables[name] = &pool.emplace_back();
    return variables[name];
}

Ref root(Ref p) {
    while (p->linked == epoch) {
        if (p->parent->linked == epoch) p->parent = p->parent->parent;
        p = p->parent;
    }
    return p;
}

void unify(Ref a, Ref b) {
    a = root(a);
    b = root(b);
    if (a == b) return;
    if (a->left == nullptr) {
        Ref tmp = a;
        a = b;
        b = tmp;
    }
    b->linked = epoch;
    b->parent = a;
    if (b->left != nullptr) {
        unify(a->left, b->left);
        unify(a->right, b->right);
    }
}

long long evaluate(Ref p) {
    p = root(p);
    if (p->left == nullptr) return 0;
    if (p->visited == epoch) return p->value;
    p->visited = epoch;
    p->value = -1;
    long long x = evaluate(p->left);
    if (x < 0) return -1;
    long long y = evaluate(p->right);
    if (y < 0) return -1;
    long long s = 1+x+y;
    p->value = (s*s+y-x) % MOD;
    return p->value;
}

long long solve() {
    std::ifstream in("0674_i_expressions.txt");
    if (!in) throw std::runtime_error("Cannot read expressions");
    std::vector<Ref> roots;
    for (std::string line; in >> line;) {
        pos = 0;
        roots.push_back(parse(line));
    }
    long long total = 0;
    for (int i = 0; i < (int)roots.size(); ++i)
        for (int j = 0; j < i; ++j) {
            ++epoch;
            Ref a = roots[i];
            unify(a, roots[j]);
            long long v = evaluate(a);
            if (v > 0) total += v;
        }
    return total % MOD;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve() << '\n';
}
