# BlockPharmaceutical

A blockchain written in Go that makes every company in the legal opioid supply chain put its own money behind each handoff.

> **Status: working prototype.** Every rule below runs on a local network and is covered by tests. The contracts have not been externally audited and cannot be upgraded once deployed. Do not use it with real money, real patients or real product.

[Quickstart](#quickstart) · [Usage](#usage) · [Architecture](#architecture) · [Development](#development) · [Contributing](#contributing)

## Problem

Companies in the legal opioid supply chain get paid whenever product moves, even when it moves to the wrong place.

Kermit, West Virginia, shows the result. In a town of about 400 people, one pharmacy took in 9 million opioid pills in two years, [according to a 2018 House hearing](https://www.govinfo.gov/content/pkg/CHRG-115hhrg30665/html/CHRG-115hhrg30665.htm). Each distributor could see only its own shipments. The bill for cases like this reached the three biggest distributors in 2022, as a settlement worth [up to $21 billion over 18 years](https://oag.dc.gov/release/ag-racine-announces-opioid-distributors-and). It also requires them to [pool their shipment data](https://www.oag.ca.gov/news/press-releases/attorney-general-bonta-drug-distributors-and-johnson-johnson-commit-26-billion).

Today's safeguards are imposed from outside: DEA production quotas, federal package tracing and court settlements. None of them pays a company to question the shipment in front of it.

## Solution

BlockPharmaceutical gives every company a financial reason to check the others. Companies still compete for business, but they share one record and gain by catching problems early. That mix of competition and cooperation is known as coopetition.

The chain is Ethereum-compatible, so bonds, stakes and rulings run as Solidity smart contracts.

```mermaid
flowchart LR
    M[Manufacturer] --> D[Distributor]
    D --> P[Pharmacy]
    P --> R[Patient]
    R -. bond unlocks .-> P
    R -. bond unlocks .-> D
    R -. bond unlocks .-> M
```

Solid arrows show product moving. Dotted arrows show bonds unlocking once a unit is dispensed.

### How it works

1. **Post a bond to join.** Manufacturers, distributors and pharmacies, including hospital pharmacies, lock up a crypto bond before they can ship or receive. It is held in a dollar-pegged token so its value stays steady, and it scales with volume so small pharmacies aren't priced out. Prescribers and labs post one too.
2. **Sign for every handoff.** Each worker has a blockchain ID that signs packages out and in. By default, a problem found later falls on the last company that signed for the package, so it pays to check before signing.
3. **Make excess volume expensive.** Everyone who handled a unit keeps part of their bond locked until a pharmacy dispenses it against a verified prescription or a hospital medication order. Shipping above a pharmacy's expected level locks up more per unit, with exceptions for places like hospices and cancer centers.
4. **Pay for accurate reports.** Any member can stake money to report tampering, missing units or abnormal volume. If the claim holds, the party at fault loses bond: the reporter gets a fixed share, a lab that ruled gets its fee, and the rest funds addiction treatment. A false claim costs the reporter the stake.
5. **Send disputes to an independent lab or inspector.** The chain can prove who signed for a bottle, but it can't see what's inside. Contested claims go to an outside lab or inspector that every member accepts when it joins.
6. **Keep personal data off the chain.** The chain stores IDs, roles and signatures. Names, licenses and patient records stay in private systems, because blockchain records can't be deleted.

### Why companies would join

The plan is to have buyers require it. Pharmacy chains and hospitals would order only from bonded suppliers, so a distributor that wants their business has to post a bond. Distributors are buyers too, so the same rule can reach manufacturers.

## Scope and limits

- **Legal supply chain only.** [About 37,700 people died in 2025](https://www.cdc.gov/nchs/data/databriefs/db580.pdf) from overdoses involving synthetic opioids, [mostly illicit fentanyl](https://www.cdc.gov/overdose-prevention/about/index.html), which is made outside this chain. For the group that includes oxycodone and hydrocodone, the figure was about 7,100.
- **Targets excess, not pain care.** Patients with valid prescriptions [already report trouble filling them](https://www.govinfo.gov/content/pkg/FR-2026-01-05/html/2025-24277.htm), so the extra bond applies only above a pharmacy's expected level.
- **Works alongside regulation.** DEA and FDA rules still apply to every member.
- **Builds on tracing.** Package-level tracing is [already federal law](https://www.fda.gov/media/182584/download), and blockchain versions [have been piloted with the FDA](https://www.fda.gov/drugs/drug-supply-chain-security-act-dscsa/dscsa-pilot-project-program). Those systems record where a package went. BlockPharmaceutical adds money at stake on each handoff.

## Quickstart

This starts a four-validator network on your machine, then moves one bottle from a manufacturer to a pharmacy and dispenses it.

You need [Go](https://go.dev/dl/) 1.26.12 or later, `curl`, and macOS or Linux. The first build downloads many dependencies and can take several minutes. Run all the steps in the same terminal, from the repository root.

**1. Build the node and the member CLI.**

```bash
go build -o build/ ./cmd/...
```

**2. Create development keys.** The two helper functions run a command as a given member and look up a member's address.

```bash
mkdir demo
echo "demo-password" > demo/password
export BPHARM_PASSWORD_FILE=demo/password
export BPHARM_RPC=http://127.0.0.1:27602
as() { local key=$1; shift; BPHARM_KEY=demo/$key.key ./build/bpharm "$@"; }
addr() { ./build/bpharm key address demo/$1.key | cut -d' ' -f2; }
for k in gov maker pharm doc; do ./build/bpharm key new demo/$k.key --light; done
```

**3. Start the network** and wait for its first blocks.

```bash
./build/blockpharmad localnet-init --operator $(addr gov) --home demo/node-home
for i in 0 1 2 3; do
  ./build/blockpharmad start --home .localnet/node$i > .localnet/node$i.log 2>&1 &
  echo $! >> .localnet/pids
done
until curl -s -H 'Content-Type: application/json' -d '{"jsonrpc":"2.0","id":1,"method":"eth_blockNumber","params":[]}' $BPHARM_RPC | grep -q '"result":"0x[1-9a-f]'; do sleep 1; done
```

**4. Deploy the contracts** with a worthless stand-in for the dollar token. The treatment fund address here is a placeholder.

```bash
echo "Members accept lab rulings." > demo/terms.md
echo '{"treatmentFund":"0x00000000000000000000000000000000000000fe"}' > demo/rules.json
as gov deploy --dev-token --config demo/rules.json --terms demo/terms.md
```

**5. Admit three members.** On a new deployment, company IDs count up from 1: the manufacturer is 1, the pharmacy 2 and the prescriber 3.

```bash
echo '{"name":"Example Company","licence":"X-1"}' > demo/record.json
as gov org admit --role manufacturer --admin $(addr maker) --monthly-doses 100000 --record demo/record.json
as gov org admit --role pharmacy --facility retail --admin $(addr pharm) --monthly-doses 1000 --record demo/record.json
as gov org admit --role prescriber --admin $(addr doc) --monthly-doses 1000 --record demo/record.json
for k in maker pharm doc; do as gov fund gas $(addr $k); done
as gov fund mint-dev-usd $(addr maker) 60000
as gov fund mint-dev-usd $(addr pharm) 5000
as gov fund mint-dev-usd $(addr doc) 2500
```

**6. Join, register a worker and post bonds.** To keep this short, each company's admin is also its worker.

```bash
join() { as $1 org join $2; as $1 worker invite $2 $(addr $1); as $1 worker accept $2; }
join maker 1
join pharm 2
join doc 3
as maker bond deposit 1 60000
as pharm bond deposit 2 5000
as doc bond deposit 3 2500
```

**7. Move a bottle and dispense it.**

```bash
UNIT=$(as maker unit commission --ndc 00000-0001-01 --doses 100 BOTTLE-1 | awk '/^unit:/ {print $2}')
as maker unit sign-out $UNIT --to 2
as pharm unit sign-in $UNIT
as gov unit show $UNIT
echo '{"name":"Pat Example","dob":"1970-01-01"}' > demo/patient.json
as doc rx issue --pharmacy 2 --ndc 00000-0001-01 --doses 100 --patient demo/patient.json --out demo/rx1.order.json
as pharm unit dispense $UNIT --order demo/rx1.order.json
as gov unit show $UNIT
as gov unit history $UNIT
```

The first `unit show` lists the bond each handler has locked. The second shows the unit dispensed and every lock back at 0.

**8. Stop the network and clean up.**

```bash
kill $(cat .localnet/pids)
rm -rf .localnet demo deployment.json
```

## Usage

There are two programs:

- **`blockpharmad`** runs a chain node.
- **`bpharm`** is the client for everyone else: governance, companies, workers, prescribers and labs.

Add `--help` to any command for its arguments and flags.

### Client settings

| Flag | Environment variable | Default | Purpose |
|---|---|---|---|
| `--rpc` | `BPHARM_RPC` | `http://127.0.0.1:8545` | JSON-RPC address of a node |
| `--deployment` | `BPHARM_DEPLOYMENT` | `deployment.json` | Contract addresses, written by `deploy` |
| `--key` | `BPHARM_KEY` | none | Encrypted key file that signs |
| `--password-file` | `BPHARM_PASSWORD_FILE` | none (prompts) | File holding the key's password |

### Client commands

| Command | Who uses it | What it does |
|---|---|---|
| `key` | Everyone | Create a signing key or show its address |
| `config`, `deploy` | Deployer | Print the default rules; deploy the contracts |
| `gov` | Governance | Accept ownership, change rates, terms, treatment fund and facility exceptions; assign a lab when a retirement draw lapses |
| `fund` | Operator | Send gas; mint the development token |
| `org` | Governance, company admins | Admit, join, show, suspend and resume companies; change volume or admin |
| `worker` | Company admins, workers | Invite, accept and remove the people who sign |
| `bond` | Company admins | Deposit and withdraw bond; send penalties to the treatment fund |
| `unit` | Workers | Commission, sign out, sign in and dispense units; show their history |
| `retirement` | Workers, labs | Request, rule on and finalize the retirement of expired, recalled or destroyed units |
| `rx` | Prescribers, pharmacies | Issue, verify and revoke signed orders |
| `report` | Any member's worker, accused companies, labs | File, contest, concede, rule on and close claims |

For example, a pharmacy worker who finds a broken seal reports the shipment **before** signing for it, so the claim falls on the sender:

```bash
bpharm report unit UNIT_ID --kind tampering --evidence photo.jpg
bpharm report show 1
```

The accused company can run `report contest 1`, which draws a lab and sends it the case. The draw takes a second transaction a couple of blocks later. The CLI sends it for you; if it is interrupted, anyone can run `report draw 1`. If it does nothing, anyone can run `report close 1` after the response window, and the claim is upheld.

### Default rules

`bpharm config` prints these as JSON. Edit the file and pass it to `deploy --config`; any value you leave out keeps its default. Governance can later change the bond, lock, penalty, fee and claim-window values with `gov apply-rates`. The 30-day period and the withdrawal delay are fixed at deployment.

| Rule | Default |
|---|---|
| Minimum bond | The larger of $0.10 per approved monthly dose and a floor: $50,000 manufacturer, $25,000 distributor, $1,000 pharmacy, $2,500 prescriber. Labs: $10,000 |
| Bond locked per dose handled | $0.02 |
| Extra lock per excess dose | $0.02 × 5 × (doses received ÷ expected level) |
| Stake to file a report | $250 |
| Penalty for an upheld unit claim | 10 × the bond locked on that unit, at least $1,000 |
| Penalty for an upheld volume claim | 10% of the company's bond, at least $1,000 |
| Reporter's share of a penalty | 30%; the rest goes to the treatment fund |
| Lab fee | $150 per case or retirement request, whatever the lab finds. A missed deadline costs the lab the same |
| Penalty for a lab whose retirement finding is overturned | $1,000 |
| Time to contest a claim | 3 days |
| Time for a lab to rule | 14 days |
| Time to challenge a confirmed retirement | 14 days; cannot exceed the withdrawal delay |
| Withdrawal delay | 14 days |

These are engineering defaults, not the result of economic modelling.

### Intended use

This project is for research, demonstration and development. It is not a certified track-and-trace system, does not make anyone compliant with DEA, FDA or privacy law, and is not medical, legal or financial advice. Use made-up companies, patients and products when you try it.

If you build on it:

- **Keep private files private.** Order files contain patient details. `*.sealed.json` and `*.commitment.json` hold the salts that hide private records. Keep them with the originals, because they are needed to prove later what was recorded.
- **Never reuse local network keys.** `localnet-init` stores validator keys unencrypted, and `key new --light` uses weak encryption.
- **Use a multisig for governance.** It decides who joins and what the rates are.

## Architecture

| Path | Contents |
|---|---|
| `app/`, `cmd/blockpharmad/` | Chain node built on Cosmos SDK, CometBFT and [Cosmos EVM](https://github.com/cosmos/evm), with Ethereum JSON-RPC |
| `contracts/src/` | The rules, in Solidity |
| `contracts/bindings/` | Generated Go bindings (do not edit) |
| `contracts/dev/` | Development-only dollar token |
| `contracts/lib/openzeppelin/` | Vendored OpenZeppelin contracts |
| `client/` | Go library for deployment, order signing and private records |
| `cmd/bpharm/` | Member CLI |
| `contracts/test/`, `test/e2e/` | Contract tests; end-to-end test on a live network |

| Contract | Role |
|---|---|
| `MemberRegistry` | Companies, their admins and workers, accepted terms, list of labs |
| `BondVault` | Bonds, locks, withdrawals, penalties, lab fees, treatment fund |
| `VolumePolicy` | Each pharmacy's expected level; each prescriber's volume |
| `Prescriptions` | Checks orders that prescribers sign off the chain (EIP-712) |
| `SupplyChain` | Units, handoffs, dispensing, retirement |
| `Reports` | Claims, stakes, lab rulings |
| `LabDraw` | Library that draws a random lab, used by `SupplyChain` and `Reports` |

The native token, PHARM, pays gas and secures the validators. Bonds use a separate dollar-pegged ERC-20 token. The default EVM chain ID is 7235711, and only addresses allowed in the chain's settings can deploy contracts.

### Design decisions

- **Admission.** Governance checks a company's licence off the chain and records only a salted hash of it.
- **Two signatures per handoff.** The sender signs out and the receiver signs in. The sender stays liable until the receiver signs.
- **Expected level.** It starts at the volume approved on admission and is updated every 30 days. The target is the doses dispensed in the last period plus 15%, moving at most 10% per period and staying within 50–150% of the approved volume. The result is multiplied by 1.5 for hospitals and by 3 for hospices and cancer centers.
- **Excess volume.** It is measured when the pharmacy signs in. The sender and the pharmacy both lock the extra bond, and the sender sets the most it will accept with `--max-surcharge`. Doses a pharmacy returns stop counting once the distributor signs for them.
- **Prescribers.** Each has an approved monthly volume. Doses above it can still be dispensed, but they don't raise the pharmacy's expected level. Orders are refused when the prescriber's bond is below half its minimum, so that one penalty doesn't cut patients off.
- **Lab draws.** The hash of a later block picks the lab, so the company asking can't know the result. Only active labs with a full bond can be drawn, never the one that filed the report. A missed deadline can take a lab below its minimum bond, and it is then left out until it tops up.
- **Lost stakes go to the treatment fund**, not to the accused, so nobody profits from provoking a false claim.
- **Silent labs.** If three labs in a row miss the deadline, the case is void and the stake is returned.
- **Expired, recalled or destroyed units.** The holder asks for up to 100 units to be retired and a drawn lab inspects them. Units keep the same lab if the holder asks again, unless that lab misses its deadline or can no longer serve. If nobody settles the draw within 256 blocks, governance picks the lab, so waiting doesn't get a new draw.
- **Challenging a retirement.** Bonds stay locked for 14 days after a lab confirms, and the units can still be reported. If a second lab upholds the claim, the first lab is penalised too.
- **Patients first.** A pharmacy that falls below its minimum bond cannot receive stock but can still dispense what it holds. A suspended pharmacy cannot.

### Known limitations

- A block proposer may be able to influence a lab draw, and so can labs that join or leave the pool just before it is settled.
- A lab's ruling on a claim cannot be appealed. Governance can suspend a lab.
- Governance is trusted to admit, suspend and set volumes fairly.
- Bond contracts depend on the dollar-pegged token keeping its value.

## Development

```bash
go vet ./...
go test -short ./...
go test ./...
```

`-short` skips the end-to-end test. The full run builds both programs and starts a four-validator network on free local ports. To reuse programs you have already built, run `BLOCKPHARMA_BIN="$PWD/build" go test ./...`.

After changing a Solidity file, regenerate the Go bindings. This needs [solc](https://github.com/ethereum/solidity/releases) 0.8.39; set `SOLC` if it is not on your `PATH`.

```bash
bash scripts/build-contracts.sh
```

## Contributing

Bug reports, ideas and pull requests are welcome.

1. **Open an issue first** for anything that changes the rules, the economics or a contract's interface.
2. **Fork the repository and branch** from the default branch. Keep each pull request to one change.
3. **Add tests.** Contract changes belong in `contracts/test/`, and changes to the CLI or node in `test/e2e/`.
4. **Regenerate the bindings** if you changed Solidity, and commit them with the source. Do not edit `contracts/bindings/` or `contracts/lib/` by hand.
5. **Before you push**, run `gofmt -l app client cmd contracts test` (it should print nothing), `go vet ./...` and `go test ./...`.
6. **In the pull request**, say what changed, why, and how you tested it. Update this README if behavior or defaults change.

Two rules have no exceptions:

- **No personal data on the chain.** Names, licences and patient details, or unsalted hashes of them, must never reach a contract or an event.
- **No secrets or real records in the repository.** That covers keys, passwords, order files and salts. Use invented data in tests.

**Security problems:** do not post exploit details in a public issue. Use GitHub's private vulnerability reporting if it is enabled on this repository; otherwise open an issue that only asks for a private contact.

## Roadmap

- [x] Pharmacy and prescriber link (proof of concept)
- [x] Signed handoff between distributor and pharmacy
- [x] Smart contract support, using [Cosmos EVM](https://github.com/cosmos/evm)
- [x] Bond contract: post, lock per unit, release on dispensing
- [x] Reports, stakes and lab rulings
- [x] Rule for setting each pharmacy's expected level
- [x] Manufacturers join the chain
- [ ] External security audit
- [ ] Economic review of the default rates

## License

BlockPharmaceutical is licensed under the [Apache License 2.0](LICENSE). By contributing, you agree that your contributions are under the same license.

The vendored OpenZeppelin contracts in `contracts/lib/openzeppelin` are under the [MIT License](contracts/lib/openzeppelin/LICENSE).
