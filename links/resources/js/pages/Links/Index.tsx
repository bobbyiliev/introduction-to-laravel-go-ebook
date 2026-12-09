import { Head, Link, usePage } from '@inertiajs/react';

interface LinkItem {
    id: number;
    title: string | null;
    url: string;
    votes: number;
    author: string;
}

interface Props {
    links: {
        data: LinkItem[];
        prev_page_url: string | null;
        next_page_url: string | null;
    };
}

type Shared = {
    name: string;
    status: string | null;
    auth: { user: { name: string } | null };
};

export default function Index({ links }: Props) {
    const { name, status, auth } = usePage<Shared>().props;

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <Head title="Top links" />

            <nav className="mx-auto flex max-w-2xl items-center justify-between p-4">
                <span className="text-lg font-semibold">{name}</span>
                <div className="flex items-center gap-3 text-sm">
                    {auth.user ? (
                        <>
                            <span>{auth.user.name}</span>
                            <a href="/links/create" className="rounded-md bg-gray-900 px-3 py-1.5 text-white">
                                Submit a link
                            </a>
                        </>
                    ) : (
                        <>
                            <a href="/login">Log in</a>
                            <a href="/register">Register</a>
                        </>
                    )}
                </div>
            </nav>

            <main className="mx-auto max-w-2xl p-4">
                {status && <p className="mb-4 rounded-md bg-green-100 p-3 text-green-800">{status}</p>}

                <h1 className="mb-4 text-2xl font-semibold">Top links</h1>
                <ul className="space-y-3">
                    {links.data.map((link) => (
                        <li
                            key={link.id}
                            className="flex items-center gap-3 rounded-md border border-gray-200 bg-white p-3"
                        >
                            {auth.user ? (
                                <Link
                                    href={`/links/${link.id}/vote`}
                                    method="post"
                                    as="button"
                                    preserveScroll
                                    className="rounded-md border border-gray-300 px-2 text-sm"
                                >
                                    ▲ {link.votes}
                                </Link>
                            ) : (
                                <a href="/login" className="rounded-md border border-gray-300 px-2 text-sm">
                                    ▲ {link.votes}
                                </a>
                            )}
                            <div>
                                <a href={link.url} className="font-medium">
                                    {link.title ?? link.url}
                                </a>
                                <p className="text-sm text-gray-500">
                                    {link.author && `by ${link.author} · `}
                                    <a href={`/links/${link.id}`}>details</a>
                                </p>
                            </div>
                        </li>
                    ))}
                </ul>

                <div className="mt-4 flex justify-between text-sm">
                    {links.prev_page_url ? <Link href={links.prev_page_url}>« Previous</Link> : <span />}
                    {links.next_page_url && <Link href={links.next_page_url}>Next »</Link>}
                </div>
            </main>
        </div>
    );
}
